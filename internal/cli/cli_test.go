package cli

import (
	"bytes"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// collection writes files into a new collection called Shop, with SERVER in
// them replaced by the address of a test server, and returns its folder.
func collection(t *testing.T, server string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Shop")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		at := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte("version: 1\n"+strings.ReplaceAll(text, "SERVER", server)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// recorder is a server that notes each request's path and Authorization.
func recorder(t *testing.T, status int) (address string, got *[]string) {
	t.Helper()
	got = &[]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = append(*got, strings.TrimSpace(r.URL.Path+" "+r.Header.Get("Authorization")))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"token":"from-login"}`))
	}))
	t.Cleanup(server.Close)
	return server.URL, got
}

func execute(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, problems bytes.Buffer
	code = Run(t.Context(), args, &out, &problems)
	return code, out.String(), problems.String()
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("%q is not in:\n%s", part, text)
		}
	}
}

const (
	passing = "name: Passes\nmethod: GET\nurl: SERVER/pass\ntests: wa.test('is 200', () => wa.expect(wa.response.status).to.equal(200))\n"
	failing = "name: Fails\nmethod: GET\nurl: SERVER/fail\ntests: wa.test('is 201', () => wa.expect(wa.response.status).to.equal(201))\n"
)

func TestPassesWhenEveryRequestDoes(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{
		"b.yaml":       "name: B at the top\nmethod: GET\nurl: SERVER/b\n",
		"Admin/a.yaml": passing,
	})
	code, out, problems := execute(t, "run", dir)
	if code != 0 || problems != "" {
		t.Errorf("exit code %d, errors %q", code, problems)
	}
	has(t, out, "Shop   2 requests", "✓ passed", "1 of 1 test", "no tests", "2 passed, 0 failed. 1 of 1 test passed.")
	if strings.Join(*got, ",") != "/b,/pass" {
		t.Errorf("sent %v, not the top of the collection and then its folder", *got)
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, server) {
		t.Errorf("the output holds a colour or an address:\n%s", out)
	}
}

func TestFailsWhenATestOrTheServerDoes(t *testing.T) {
	server, _ := recorder(t, 200)
	code, out, _ := execute(t, "run", collection(t, server, map[string]string{"a.yaml": failing, "b.yaml": passing}))
	if code != 1 {
		t.Errorf("exit code %d for a failed test", code)
	}
	has(t, out, "✗ failed", "- is 201: expected 200 to equal 201", "1 passed, 1 failed")

	down := httptest.NewServer(nil)
	down.Close()
	code, out, _ = execute(t, "run", collection(t, down.URL, map[string]string{"a.yaml": passing}))
	if code != 1 {
		t.Errorf("exit code %d for a server that is down", code)
	}
	has(t, out, "- Could not connect", "tests not run")
	if strings.Contains(out, strings.TrimPrefix(down.URL, "http://")) {
		t.Errorf("the output holds the address:\n%s", out)
	}
}

func TestA500WithNoTestsPasses(t *testing.T) {
	server, _ := recorder(t, 500)
	code, out, _ := execute(t, "run", collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER\n"}))
	if code != 0 {
		t.Errorf("exit code %d", code)
	}
	has(t, out, "500", "no tests")
}

func TestAFailingScriptSaysWhy(t *testing.T) {
	server, got := recorder(t, 200)
	code, out, _ := execute(t, "run", collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER\npre: throw new Error('no luck')\n"}))
	if code != 1 || len(*got) != 0 {
		t.Errorf("exit code %d, sent %v", code, *got)
	}
	has(t, out, "The Before request script failed", "no luck")
}

func TestRunsOneFolderWithItsSignIn(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{
		"top.yaml":            "name: Top\nmethod: GET\nurl: SERVER/top\n",
		"Users/.folder.yaml":  "auth: bearer\nbearer:\n  token: '{{token}}'\n",
		"Users/list.yaml":     "name: List\nmethod: GET\nurl: SERVER/users\nauth: inherit\n",
		"Orders/another.yaml": "name: Orders\nmethod: GET\nurl: SERVER/orders\n",
	})
	code, out, _ := execute(t, "run", "--folder", "Users", "--var", "token=a=b", dir)
	if code != 0 || strings.Join(*got, ",") != "/users Bearer a=b" {
		t.Errorf("exit code %d, sent %v", code, *got)
	}
	has(t, out, "Shop / Users   1 request\n")

	code, _, problems := execute(t, "run", "--folder", "Nobody", dir)
	if code != 2 {
		t.Errorf("exit code %d for a folder that does not exist", code)
	}
	has(t, problems, "Nobody")
}

func TestATokenGoesFromOneRequestToTheNext(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{
		"1.yaml": "name: 1 Log in\nmethod: POST\nurl: SERVER/login\ntests: wa.environment.set('token', wa.response.json().token)\n",
		"2.yaml": "name: 2 Use it\nmethod: GET\nurl: SERVER/me\nauth: bearer\nbearer:\n  token: '{{token}}'\n",
	})
	code, out, _ := execute(t, "run", dir)
	if code != 0 || strings.Join(*got, ",") != "/login,/me Bearer from-login" {
		t.Errorf("exit code %d, sent %v:\n%s", code, *got, out)
	}
	if strings.Contains(out, "from-login") {
		t.Error("the output holds the token")
	}
}

func TestVariablesComeFromTheFileAndTheFlags(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/{{a}}/{{b}}/{{c}}\n"})
	env := filepath.Join(t.TempDir(), "ci.yaml")
	if err := os.WriteFile(env, []byte("version: 1\nname: CI\nvariables:\n  - {key: a, value: file}\n  - {key: b, value: file}\n  - {key: c, value: file}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WAYFARE_TEST_C", "shell")
	code, _, problems := execute(t, "run", "--env-file", env, "--var", "b=flag", "--var-env", "c=WAYFARE_TEST_C", dir)
	if code != 0 || strings.Join(*got, ",") != "/file/flag/shell" {
		t.Errorf("exit code %d, sent %v, %s", code, *got, problems)
	}

	code, out, _ := execute(t, "run", dir)
	if code != 1 || len(*got) != 1 {
		t.Errorf("exit code %d, sent %v with a variable missing", code, *got)
	}
	has(t, out, "Variable has no value: {{a}}")
}

// A wrong flag may hold a secret, such as --var-env token=$TOKEN.
func TestAWrongVariableIsRefusedWithoutItsText(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": passing})
	for _, flag := range [][]string{{"--var", "SECRET"}, {"--var-env", "SECRET"}, {"--var-env", "token=SECRET"}, {"--var-env", "token="}} {
		code, out, problems := execute(t, "run", flag[0], flag[1], dir)
		if code != 2 || len(*got) != 0 {
			t.Errorf("%v: exit code %d, sent %v", flag, code, *got)
		}
		has(t, problems, flag[0])
		if strings.Contains(out+problems, "SECRET") {
			t.Errorf("%v is in the output: %s", flag, problems)
		}
	}
}

func TestWhatStopsARunBeforeItStarts(t *testing.T) {
	server, got := recorder(t, 200)
	good := collection(t, server, map[string]string{"a.yaml": passing})
	broken := collection(t, server, map[string]string{"a.yaml": passing, "broken.yaml": "<<<<<<< HEAD\n"})
	// the folder that holds the collections, given in place of one of them
	above := collection(t, server, map[string]string{"One/a.yaml": passing, "One/Users/b.yaml": failing})
	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"no command":        {nil, "Usage"},
		"another command":   {[]string{"walk"}, "walk"},
		"no folder":         {[]string{"run"}, "collection folder"},
		"flag after folder": {[]string{"run", good, "--bail"}, "after the flags"},
		"unknown flag":      {[]string{"run", "--nope", good}, "nope"},
		"timeout":           {[]string{"run", "--timeout", "-1", good}, "--timeout"},
		"iterations":        {[]string{"run", "--iterations", "0", good}, "iterations"},
		"missing folder":    {[]string{"run", filepath.Join(good, "gone")}, "gone"},
		"a file":            {[]string{"run", filepath.Join(good, "a.yaml")}, "not a folder"},
		"no requests":       {[]string{"run", t.TempDir()}, "no requests"},
		"broken request":    {[]string{"run", broken}, "broken.yaml"},
		"many collections":  {[]string{"run", above}, "One/Users"},
		"no environment":    {[]string{"run", "--env-file", filepath.Join(good, "gone"), good}, "environment"},
	} {
		code, _, problems := execute(t, c.args...)
		if code != 2 {
			t.Errorf("%s: exit code %d", name, code)
		}
		has(t, problems, c.says)
	}
	if len(*got) != 0 {
		t.Errorf("sent %v", *got)
	}
}

func TestBailStopsAtTheFirstFailure(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": failing, "b.yaml": passing})
	code, out, _ := execute(t, "run", "--bail", "--iterations", "2", dir)
	if code != 1 || len(*got) != 1 {
		t.Errorf("exit code %d, sent %v", code, *got)
	}
	has(t, out, "Iteration 1 of 2", "0 passed, 1 failed, 3 not run")
}

func TestAStoppedRunIsAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		cancel()
		select { // until the client is gone
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer server.Close()
	dir := collection(t, server.URL, map[string]string{"a.yaml": passing, "b.yaml": failing})
	junit := filepath.Join(t.TempDir(), "report.xml")
	var out, problems bytes.Buffer
	if code := Run(ctx, []string{"run", "--junit", junit, dir}, &out, &problems); code != 2 {
		t.Errorf("exit code %d", code)
	}
	has(t, out.String(), "2 not run")
	data, err := os.ReadFile(junit)
	if err != nil {
		t.Fatal(err)
	}
	has(t, string(data), `tests="2" failures="0" skipped="2"`)
	has(t, problems.String(), "stopped")
}

func TestWarnsOfAMissingSecret(t *testing.T) {
	server, _ := recorder(t, 401)
	dir := collection(t, server, map[string]string{"a.yaml": "name: Mine\nmethod: GET\nurl: SERVER\nauth: bearer\n"})
	code, _, problems := execute(t, "run", dir)
	if code != 0 {
		t.Errorf("exit code %d", code)
	}
	has(t, problems, "Warning: Mine sends a bearer token, and has none")
}

func TestARunChangesNoFile(t *testing.T) {
	server, _ := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER\npre: wa.environment.set('a', '1')\n"})
	t.Setenv("TMPDIR", t.TempDir())
	read := func() string {
		var all strings.Builder
		err := fs.WalkDir(os.DirFS(filepath.Dir(dir)), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			all.WriteString(path + " " + info.Mode().String() + " " + info.ModTime().String() + "\n")
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return all.String()
	}
	before := read()
	if code, _, _ := execute(t, "run", dir); code != 0 {
		t.Errorf("exit code %d", code)
	}
	if after := read(); after != before {
		t.Errorf("before:\n%s\nafter:\n%s", before, after)
	}
	left, err := os.ReadDir(os.Getenv("TMPDIR"))
	if err != nil || len(left) != 0 {
		t.Errorf("left %v in the temporary folder, %v", left, err)
	}
}

func TestWritesTheReports(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{
		"a.yaml": failing,
		"b.yaml": "name: Script\nmethod: GET\nurl: SERVER/{{key}}\npre: throw new Error('no luck')\n",
		"c.yaml": passing,
	})
	folder := t.TempDir()
	junit, asJSON := filepath.Join(folder, "report.xml"), filepath.Join(folder, "report.json")
	code, _, problems := execute(t, "run", "--var", "key=SECRET", "--junit", junit, "--json", asJSON, dir)
	if code != 1 || problems != "" {
		t.Errorf("exit code %d, %s", code, problems)
	}
	for path, parts := range map[string][]string{
		junit:  {`<testsuites name="Shop" tests="3" failures="2"`, `<testcase name="is 201"`, "The Before request script failed: ", "no luck"},
		asJSON: {`"collection": "Shop"`, `"passed": 1`, `"state": "failed"`, "no luck"},
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		has(t, string(data), parts...)
		if strings.Contains(string(data), "SECRET") || strings.Contains(string(data), server) {
			t.Errorf("%s holds a variable's value or an address", path)
		}
	}

	sent := len(*got)
	for _, flags := range [][]string{{"--junit", filepath.Join(folder, "gone", "a.xml")}, {"--junit", junit, "--json", junit}} {
		if code, _, _ := execute(t, append(append([]string{"run"}, flags...), dir)...); code != 2 || len(*got) != sent {
			t.Errorf("%v: exit code %d, sent %d", flags, code, len(*got)-sent)
		}
	}
	// a folder cannot be written over
	if code, _, _ := execute(t, "run", "--junit", folder, dir); code != 2 {
		t.Errorf("exit code %d for a report that could not be written", code)
	}
}

func TestSaysItsVersion(t *testing.T) {
	if code, out, _ := execute(t, "--version"); code != 0 || out != "wayfare-cli dev\n" {
		t.Errorf("exit code %d, %q", code, out)
	}
}

func TestPlainKeepsTextOnOneLine(t *testing.T) {
	if got := plain("a\n::error\x1b[2Jb\t c"); got != "a ::error [2Jb c" {
		t.Errorf("got %q", got)
	}
}

func TestHelpNamesEveryFlag(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"run", "--help"}} {
		code, out, _ := execute(t, args...)
		if code != 0 {
			t.Errorf("%v: exit code %d", args, code)
		}
		has(t, out, "--folder", "--env-file", "--var ", "--var-env", "--iterations", "--delay", "--bail", "--timeout", "--insecure", "--junit", "--json")
	}
}
