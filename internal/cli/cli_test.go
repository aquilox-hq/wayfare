package cli

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"wayfare/internal/formats/postman"
	"wayfare/internal/formats/wayfare"
	"wayfare/internal/store/appfolders"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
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

// TestMain keeps the reports of the tests' runs out of the computer's own
// temporary folder.
func TestMain(m *testing.M) {
	temp, err := os.MkdirTemp("", "wayfare-cli-test-")
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"TMPDIR", "TMP"} { // Windows reads TMP
		if err := os.Setenv(name, temp); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	if err := os.RemoveAll(temp); err != nil {
		panic(err)
	}
	os.Exit(code)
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
	has(t, out, "- The Before request script failed: ", "no luck")
	if strings.Count(out, "no luck") != 1 {
		t.Errorf("the reason is there more than once:\n%s", out)
	}
}

func TestTheReportsNameAMissingVariable(t *testing.T) {
	server, _ := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/{{page}}\n"})
	to := t.TempDir()
	reports := []string{filepath.Join(to, "r.json"), filepath.Join(to, "r.xml")}
	_, out, _ := execute(t, "run", dir, "-o", reports[0], "-o", reports[1])
	const reason = "Variable has no value: {{page}}"
	has(t, out, reason)
	for _, name := range reports {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		has(t, string(data), reason)
	}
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
	code, _, problems := execute(t, "run", "--env", env, "--var", "b=flag", "--var-env", "c=WAYFARE_TEST_C", dir)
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
		"no command":       {nil, "Usage"},
		"another command":  {[]string{"walk"}, "walk"},
		"no folder":        {[]string{"run"}, "give one collection"},
		"no quotes":        {[]string{"run", "System", "Design"}, "in quotes"},
		"unknown flag":     {[]string{"run", "--nope", good}, "nope"},
		"timeout":          {[]string{"run", "--timeout", "-1", good}, "--timeout"},
		"retries":          {[]string{"run", "--retries", "6", good}, "--retries"},
		"quiet, verbose":   {[]string{"run", "-q", "-v", good}, "--quiet"},
		"report's ending":  {[]string{"run", "-o", "report.txt", good}, ".xml"},
		"iterations":       {[]string{"run", "--iterations", "0", good}, "iterations"},
		"missing folder":   {[]string{"run", filepath.Join(good, "gone")}, "gone"},
		"a file":           {[]string{"run", filepath.Join(good, "a.yaml")}, "exported Wayfare or Postman"},
		"no requests":      {[]string{"run", t.TempDir()}, "no requests"},
		"broken request":   {[]string{"run", broken}, "broken.yaml"},
		"many collections": {[]string{"run", above}, "One/Users"},
		"no environment":   {[]string{"run", "--env", filepath.Join(good, "gone"), good}, "environment"},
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
	if code := Run(ctx, []string{"run", "-o", junit, dir}, &out, &problems); code != 2 {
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
	// The names and what is in the files, not their times: Windows may record the
	// time of a folder late, so it can change with nothing written.
	read := func() string {
		var all strings.Builder
		err := fs.WalkDir(os.DirFS(filepath.Dir(dir)), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			all.WriteString(path + "\n")
			if d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(filepath.Join(filepath.Dir(dir), path))
			all.Write(data)
			return err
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
	code, _, problems := execute(t, "run", "--var", "key=SECRET", "--output", junit, "-o", asJSON, dir)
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
	for _, flags := range [][]string{{"-o", filepath.Join(folder, "gone", "a.xml")}, {"-o", junit, "-o", junit}} {
		if code, _, _ := execute(t, append(append([]string{"run"}, flags...), dir)...); code != 2 || len(*got) != sent {
			t.Errorf("%v: exit code %d, sent %d", flags, code, len(*got)-sent)
		}
	}
	// a folder cannot be written over
	taken := filepath.Join(folder, "taken.xml")
	if err := os.Mkdir(taken, 0o700); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := execute(t, "run", "-o", taken, dir); code != 2 {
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
		has(t, out, "--folder", "-e, --env", "--var ", "--var-env", "--iterations", "--delay", "--bail", "--timeout", "--retries", "--no-redirects", "--insecure", "-o, --output", "-q, --quiet", "-v, --verbose")
	}
}

func TestTheFlagsMayFollowTheCollection(t *testing.T) {
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"top.yaml": passing, "Admin/a.yaml": "name: A\nmethod: GET\nurl: SERVER/{{page}}\n"})
	code, _, problems := execute(t, "run", "--var", "page=wrong", dir, "--folder", "Admin", "--var", "page=a")
	if code != exitPassed || strings.Join(*got, ",") != "/a" {
		t.Errorf("exit code %d, sent %v: %s", code, *got, problems)
	}
}

// appOf gives the test a home of its own, and returns where the app keeps its
// files there.
func appOf(t *testing.T) appfolders.Folders {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} { // macOS, Linux, Windows
		t.Setenv(name, home)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	return appfolders.In(config)
}

func TestFindsACollectionOfTheAppByItsName(t *testing.T) {
	app := appOf(t)
	server, got := recorder(t, 200)
	put := func(dir, page string) {
		t.Helper()
		request := "version: 1\nname: A\nmethod: GET\nurl: " + server + "/" + page + "\n"
		if err := errors.Join(os.MkdirAll(dir, 0o700), os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(request), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(app.Collections, "System Design"), "app")
	t.Chdir(t.TempDir())

	if code, out, problems := execute(t, "run", "System Design"); code != exitPassed || !strings.Contains(out, "System Design") {
		t.Errorf("by its name: exit code %d: %s%s", code, out, problems)
	}
	put("System Design", "here")
	if code, _, problems := execute(t, "run", "System Design"); code != exitPassed {
		t.Errorf("a folder: exit code %d: %s", code, problems)
	}
	if strings.Join(*got, ",") != "/app,/here" {
		t.Errorf("sent %v", *got)
	}
	for _, name := range []string{"Other", "../environments", "..", ""} {
		if code, _, problems := execute(t, "run", name); code != exitError || problems == "" {
			t.Errorf("%q: exit code %d: %s", name, code, problems)
		}
	}
}

func TestRunsAnExportedFile(t *testing.T) {
	app := appOf(t)
	server, got := recorder(t, 200)
	tree := storage.Tree{
		Name:     "Shop",
		Requests: []storage.Request{{Name: "Top", Method: "GET", URL: "{{baseUrl}}/top"}},
		Folders: []storage.Folder{{
			Name:     "Users",
			SignIn:   storage.SignIn{Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "{{token}}"}},
			Requests: []storage.Request{{Name: "List", Method: "GET", URL: "{{baseUrl}}/users", Auth: storage.AuthInherit}},
		}},
	}
	staging := environment.Environment{Name: "Staging", Variables: []environment.Variable{{Key: "baseUrl", Value: server}}}
	ofWayfare, err := wayfare.Encode(tree, []environment.Environment{staging})
	if err != nil {
		t.Fatal(err)
	}
	ofPostman, err := postman.Encode(tree)
	if err != nil {
		t.Fatal(err)
	}
	postmanEnv, err := postman.EncodeEnvironment(staging)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{"wayfare.json": ofWayfare, "postman.json": ofPostman, "env.json": postmanEnv} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	for _, args := range [][]string{{"wayfare.json", "-e", "Staging"}, {"postman.json", "-e", "env.json"}} {
		*got = nil
		code, out, problems := execute(t, append([]string{"run", "--var", "token=abc"}, args...)...)
		if code != exitPassed || problems != "" || strings.Join(*got, ",") != "/top,/users Bearer abc" {
			t.Errorf("%v: exit code %d, sent %v: %s", args, code, *got, problems)
		}
		has(t, out, "Shop   2 requests")
	}
	*got = nil
	if code, _, _ := execute(t, "run", "wayfare.json", "--env", "Staging", "--folder", "Users", "--var", "token=abc"); code != exitPassed || strings.Join(*got, ",") != "/users Bearer abc" {
		t.Errorf("one folder: exit code %d, sent %v", code, *got)
	}
	if _, err := os.Stat(app.Environments); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a run made the app's folder of environments: %v", err)
	}
}

func TestFindsAnEnvironmentOfTheAppByItsName(t *testing.T) {
	app := appOf(t)
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/{{page}}\n"})
	if _, err := (environment.Store{Dir: app.Environments}).Add(environment.Environment{Name: "My Staging", Variables: []environment.Variable{{Key: "page", Value: "app"}}}); err != nil {
		t.Fatal(err)
	}
	if code, _, problems := execute(t, "run", dir, "-e", "My Staging"); code != exitPassed || strings.Join(*got, ",") != "/app" {
		t.Errorf("exit code %d, sent %v: %s", code, *got, problems)
	}
	// A folder of the same name, where the command runs, is not the environment.
	t.Chdir(t.TempDir())
	if err := os.Mkdir("My Staging", 0o700); err != nil {
		t.Fatal(err)
	}
	if code, _, problems := execute(t, "run", dir, "-e", "My Staging"); code != exitPassed || strings.Join(*got, ",") != "/app,/app" {
		t.Errorf("beside a folder: exit code %d, sent %v: %s", code, *got, problems)
	}
	code, _, problems := execute(t, "run", dir, "-e", "Other")
	if code != exitError || len(*got) != 2 {
		t.Errorf("exit code %d, sent %v", code, *got)
	}
	has(t, problems, "no environment of that name")
}

func TestDecryptsTheSecretsOfTheAppAndNamesTheOnesItCannot(t *testing.T) {
	app := appOf(t)
	server, got := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/{{token}}\n"})
	store := environment.Store{Dir: app.Environments, Key: secrets.Key{File: app.SecretsKey}}
	env, err := store.Add(environment.Environment{Name: "Staging", Variables: []environment.Variable{{Key: "token", Value: "hidden", Secret: true}}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(app.Environments, env.ID+".yaml")
	for _, asked := range []string{"Staging", file} {
		if code, _, problems := execute(t, "run", dir, "-e", asked); code != exitPassed || problems != "" {
			t.Errorf("%s: exit code %d: %s", asked, code, problems)
		}
	}
	// As on a CI server, which has the file but not the key.
	if err := os.Remove(app.SecretsKey); err != nil {
		t.Fatal(err)
	}
	code, _, problems := execute(t, "run", dir, "-e", file)
	if code != exitFailed {
		t.Errorf("exit code %d", code)
	}
	has(t, problems, "the Secret value of token cannot be decrypted")
	if code, _, problems := execute(t, "run", dir, "-e", file, "--var", "token=given"); code != exitPassed || problems != "" {
		t.Errorf("exit code %d: %s", code, problems)
	}
	if strings.Join(*got, ",") != "/hidden,/hidden,/given" {
		t.Errorf("sent %v", *got)
	}
}

func TestWithoutAnOutputTheReportIsTemporary(t *testing.T) {
	server, _ := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": failing})
	code, out, problems := execute(t, "run", dir)
	if code != exitFailed || problems != "" {
		t.Errorf("exit code %d: %s", code, problems)
	}
	_, path, found := strings.Cut(strings.TrimSpace(out), "Report: ")
	if !found {
		t.Fatalf("no report in:\n%s", out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	has(t, string(data), `"collection": "Shop"`, `"failed": 1`)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("others may read the report: %v", info.Mode())
	}

	// With nowhere to put it, the run still counts as it went.
	for _, name := range []string{"TMPDIR", "TMP"} {
		t.Setenv(name, filepath.Join(dir, "gone"))
	}
	code, _, problems = execute(t, "run", dir)
	if code != exitFailed {
		t.Errorf("exit code %d", code)
	}
	has(t, problems, "Warning: could not write the report")
	if code, out, _ := execute(t, "run", dir, "-o", filepath.Join(dir, "report.json")); code != exitFailed || strings.Contains(out, "Report:") {
		t.Errorf("exit code %d with --output:\n%s", code, out)
	}
}

func TestQuietAndVerbose(t *testing.T) {
	server, _ := recorder(t, 200)
	dir := collection(t, server, map[string]string{"a.yaml": failing, "b.yaml": passing + "pre: console.log('LOGGED')\n"})
	_, out, _ := execute(t, "run", "-q", dir)
	has(t, out, "Fails", "- is 201: ", "1 passed, 1 failed")
	if strings.Contains(out, "Passes") || strings.Contains(out, "Shop   ") {
		t.Errorf("--quiet wrote more than what failed:\n%s", out)
	}
	_, out, _ = execute(t, "run", "--verbose", dir)
	has(t, out, "Passes", "✓ is 200", "- is 201: ", "22 bytes", "Waiting ")
	if strings.Contains(out, server) || strings.Contains(out, "from-login") || strings.Contains(out, "LOGGED") {
		t.Errorf("--verbose wrote an address, a body or a log:\n%s", out)
	}
}

func TestRedirectsAndRetries(t *testing.T) {
	sent := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent++
		switch {
		case r.URL.Path == "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case r.URL.Path == "/busy" && sent == 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()
	moved := collection(t, server.URL, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/old\n"})
	_, out, _ := execute(t, "run", "-v", moved)
	has(t, out, " 200 ", "1 redirect")
	_, out, _ = execute(t, "run", "--no-redirects", moved)
	has(t, out, " 302 ")

	sent = 0
	busy := collection(t, server.URL, map[string]string{"a.yaml": "name: A\nmethod: GET\nurl: SERVER/busy\n"})
	_, out, _ = execute(t, "run", "-v", "--retries", "1", busy)
	has(t, out, " 200 ", "sent 2 times")
}

func TestSaysWhyARequestCouldNotBeTried(t *testing.T) {
	server, got := recorder(t, 200)
	for body, want := range map[string]string{
		"url: ftp://SECRET.test\n": "Could not be tried: the address is not valid",
		"url: SERVER\nmethod: POST\nbody:\n  type: binary\n  file: /SECRET/photo.png\n": "Could not be tried: a file to send is not there",
	} {
		report := filepath.Join(t.TempDir(), "r.xml")
		code, out, problems := execute(t, "run", collection(t, server, map[string]string{"a.yaml": "name: A\n" + body}), "-o", report)
		data, err := os.ReadFile(report)
		if code != exitFailed || len(*got) != 0 || err != nil {
			t.Errorf("exit code %d, sent %v, %v", code, *got, err)
		}
		has(t, out, want)
		has(t, string(data), want)
		if strings.Contains(out+problems+string(data), "SECRET") {
			t.Errorf("the address or the path is in the output:\n%s", out)
		}
	}
}

func TestSaysWhenAPathCannotBeOpened(t *testing.T) {
	appOf(t)
	server, _ := recorder(t, 200)
	good := collection(t, server, map[string]string{"a.yaml": passing})
	// Every system refuses a name this long, whoever runs the test.
	long := strings.Repeat("x", 5000)
	for _, args := range [][]string{{"run", long}, {"run", good, "--env", long}} {
		if code, _, problems := execute(t, args...); code != exitError || !strings.Contains(problems, "could not open") {
			t.Errorf("exit code %d: %.200s", code, problems)
		}
	}
}
