package script

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"wayfare/internal/core/engine"
)

func reply() engine.Response {
	return engine.Response{
		Status:   200,
		Line:     "200 OK",
		Headers:  []engine.Header{{Key: "Content-Type", Value: "application/json"}, {Key: "X-Tag", Value: "a"}, {Key: "x-tag", Value: "b"}},
		Cookies:  []engine.Cookie{{Name: "session", Value: "abc", Domain: "a.test"}, {Name: "gone", Value: "x", Removed: true}},
		Body:     `{"name":"Ada","tags":["x","y"],"n":{"deep":1}}`,
		Duration: 120,
		Size:     48,
		Shown:    48, // the whole of it
	}
}

func after() Input {
	r := reply()
	return Input{
		Event:          After,
		Request:        Request{Method: "POST", URL: "https://a.test/users?page=2", Headers: []engine.Header{{Key: "Accept", Value: "*/*"}}, Body: `{"q":1}`},
		Response:       &r,
		HasEnvironment: true,
		Scopes: Scopes{
			Environment: map[string]string{"base": "https://a.test", "token": "t1"},
			Collection:  map[string]string{"c": "from collection"},
			Globals:     map[string]string{"g": "from globals", "token": "global token"},
		},
	}
}

func before() Input {
	in := after()
	in.Event = Before
	in.Response = nil
	return in
}

// passes runs a script of tests, and wants every one to pass.
func passes(t *testing.T, in Input, source string) Result {
	t.Helper()
	r := Run(context.Background(), source, in)
	if r.Error != "" {
		t.Fatalf("Error = %q", r.Error)
	}
	if len(r.Tests) == 0 {
		t.Fatal("no tests ran")
	}
	for _, test := range r.Tests {
		if !test.Passed {
			t.Errorf("%q failed: %s", test.Name, test.Error)
		}
	}
	return r
}

func TestPassAndFail(t *testing.T) {
	r := Run(context.Background(), `
		wa.test('status is 200', () => wa.expect(wa.response.status).toBe(200));
		wa.test('status is 404', () => wa.expect(wa.response.status).toBe(404));
	`, after())
	if r.Error != "" {
		t.Fatalf("Error = %q", r.Error)
	}
	if len(r.Tests) != 2 || !r.Tests[0].Passed || r.Tests[1].Passed {
		t.Fatalf("Tests = %+v", r.Tests)
	}
	if r.Tests[1].Error != "expected 200 to be 404" {
		t.Errorf("Error = %q", r.Tests[1].Error)
	}
}

func TestResponseValues(t *testing.T) {
	passes(t, after(), `
		wa.test('parts', () => {
			wa.expect(wa.response.statusText).toBe('OK');
			wa.expect(wa.response.headers.get('CONTENT-type')).toBe('application/json');
			wa.expect(wa.response.headers.get('x-tag')).toBe('a, b');
			wa.expect(wa.response.headers.get('missing')).toBe(undefined);
			wa.expect(wa.response.time).toBe(120);
			wa.expect(wa.response.size).toBe(48);
			const body = wa.response.json();
			wa.expect(body.name).toBe('Ada');
			wa.expect(body).toHaveProperty('n.deep');
			wa.expect(body.tags).toEqual(['x', 'y']);
			wa.expect(body.tags).toContain('y');
			wa.expect(wa.response.body).toMatch('^\\{');
			wa.expect(wa.response.time).toBeGreaterThan(100);
			wa.expect(wa.response.time).toBeLessThan(200);
			wa.expect(body.name).not.toBe('Bob');
		});
	`)
}

func TestChaiChecks(t *testing.T) {
	passes(t, after(), `
		const body = wa.response.json();
		wa.test('equality', () => {
			wa.expect(200).to.equal(200);
			wa.expect(body.tags).to.eql(['x', 'y']);
			wa.expect(body).to.deep.equal({name: 'Ada', tags: ['x', 'y'], n: {deep: 1}});
			wa.expect(body.name).to.not.equal('Bob');
		});
		wa.test('truth', () => {
			wa.expect(true).to.be.true;
			wa.expect(false).to.be.false;
			wa.expect(null).to.be.null;
			wa.expect(undefined).to.be.undefined;
			wa.expect(1).to.be.ok;
			wa.expect(body).to.exist;
			wa.expect([]).to.be.empty;
			wa.expect(body.tags).to.not.be.empty;
			wa.expect(NaN).to.be.NaN;
		});
		wa.test('numbers', () => {
			wa.expect(5).to.be.above(4).and.below(6);
			wa.expect(5).to.be.at.least(5).and.at.most(5);
			wa.expect(5).to.be.within(1, 10);
			wa.expect(0.1 + 0.2).to.be.closeTo(0.3, 0.001);
		});
		wa.test('types', () => {
			wa.expect('x').to.be.a('string');
			wa.expect(1).to.be.a('number');
			wa.expect([]).to.be.an('array');
			wa.expect({}).to.be.an('object');
			wa.expect(body.name).to.be.a('string').that.equals('Ada');
		});
		wa.test('including', () => {
			wa.expect('hello').to.include('ell');
			wa.expect(body.tags).to.include('x');
			wa.expect(body).to.include({name: 'Ada'});
			wa.expect(body.tags).to.not.include('z');
			wa.expect([{a: 1}]).to.deep.include({a: 1});
			wa.expect('hello').to.contain('ell');
			wa.expect('hello').to.have.string('ell');
		});
		wa.test('properties and length', () => {
			wa.expect(body).to.have.property('name');
			wa.expect(body).to.have.property('name', 'Ada');
			wa.expect(body).to.have.nested.property('n.deep', 1);
			wa.expect(body).to.not.have.property('missing');
			wa.expect(body).to.have.property('tags').with.lengthOf(2);
			wa.expect(body.tags).to.have.lengthOf(2);
			wa.expect(body.tags).to.have.length(2);
			wa.expect(body.tags).to.have.length.above(1);
			wa.expect(body.tags).to.have.lengthOf.at.most(2);
		});
		wa.test('keys and members', () => {
			wa.expect({a: 1, b: 2}).to.have.all.keys('a', 'b');
			wa.expect({a: 1, b: 2}).to.have.any.keys('a', 'z');
			wa.expect({a: 1, b: 2}).to.contain.keys('a');
			wa.expect({a: 1, b: 2}).to.have.keys(['a', 'b']);
			wa.expect([1, 2, 3]).to.have.members([3, 2, 1]);
			wa.expect([1, 2, 3]).to.include.members([1, 2]);
			wa.expect(2).to.be.oneOf([1, 2, 3]);
		});
		wa.test('matching', () => {
			wa.expect('abc').to.match(/b/);
			wa.expect('abc').to.match('^a');
			wa.expect(5).to.satisfy((n) => n > 4);
			wa.expect(() => { throw new Error('boom'); }).to.throw();
			wa.expect(() => { throw new Error('boom'); }).to.throw('boom');
			wa.expect(() => {}).to.not.throw();
			wa.expect(new Error('x')).to.be.instanceOf(Error);
		});
	`)
}

func TestChaiMessages(t *testing.T) {
	r := Run(context.Background(), `
		wa.test('a', () => wa.expect(1).to.equal(2));
		wa.test('b', () => wa.expect(1).to.not.equal(1));
		wa.test('c', () => wa.expect([1]).to.have.lengthOf(3));
		wa.test('d', () => wa.expect({}).to.have.property('x'));
		wa.test('e', () => wa.expect('a').to.be.a('number'));
		wa.test('f', () => wa.expect(1).not.to.be.ok);
	`, after())
	want := []string{
		"expected 1 to equal 2",
		"expected 1 not to equal 1",
		"expected [1] to have a length of 3",
		`expected {} to have the property "x"`,
		"expected \"a\" to be a number",
		"expected 1 not to be truthy",
	}
	for i, test := range r.Tests {
		if test.Passed || test.Error != want[i] {
			t.Errorf("test %d: passed %v, %q, want %q", i, test.Passed, test.Error, want[i])
		}
	}
}

func TestNotFailsWhenItHolds(t *testing.T) {
	r := Run(context.Background(), `wa.test('x', () => wa.expect(1).not.toBe(1));`, after())
	if r.Tests[0].Passed || r.Tests[0].Error != "expected 1 not to be 1" {
		t.Errorf("%+v", r.Tests[0])
	}
}

func TestSkip(t *testing.T) {
	r := Run(context.Background(), `
		wa.test.skip('later', () => { throw new Error('never run'); });
		pm.test.skip('also later');
		wa.test('now', () => {});
	`, after())
	if r.Error != "" || len(r.Tests) != 3 || !r.Tests[0].Skipped || r.Tests[0].Passed || !r.Tests[1].Skipped || !r.Tests[2].Passed {
		t.Errorf("%+v", r)
	}
}

func TestThrowInTest(t *testing.T) {
	r := Run(context.Background(), `wa.test('boom', () => { throw new Error('boom'); });
	          wa.test('after', () => {});`, after())
	if len(r.Tests) != 2 || r.Tests[0].Error != "boom" || !r.Tests[1].Passed {
		t.Errorf("%+v", r.Tests)
	}
}

func TestBadJSONFailsOnlyThatTest(t *testing.T) {
	in := after()
	in.Response.Body = "<html>"
	r := Run(context.Background(), `wa.test('json', () => wa.response.json());`, in)
	if r.Error != "" || r.Tests[0].Passed || r.Tests[0].Error == "" {
		t.Errorf("%+v", r)
	}
}

func TestSyntaxError(t *testing.T) {
	r := Run(context.Background(), `wa.test('x', () => {`, after())
	if r.Error == "" || len(r.Tests) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestThrowOutsideTestKeepsEarlierTests(t *testing.T) {
	r := Run(context.Background(), `wa.test('first', () => {}); throw new Error('late');`, after())
	if r.Error != "late" || len(r.Tests) != 1 {
		t.Errorf("%+v", r)
	}
}

func TestTestNeedsAFunction(t *testing.T) {
	r := Run(context.Background(), `wa.test('x', 1);`, after())
	if !strings.Contains(r.Error, "needs a function") {
		t.Errorf("Error = %q", r.Error)
	}
}

func TestDoneCallbackStyle(t *testing.T) {
	r := Run(context.Background(), `
		pm.test('ok', function (done) { done(); });
		pm.test('bad', function (done) { done(new Error('nope')); });
	`, after())
	if !r.Tests[0].Passed || r.Tests[1].Passed || r.Tests[1].Error != "nope" {
		t.Errorf("%+v", r.Tests)
	}
}

func TestConsole(t *testing.T) {
	r := Run(context.Background(), `
		console.log('a', 1, {b: 2}, [3]);
		console.info('i'); console.warn('w'); console.error('e'); console.debug('d');
	`, after())
	want := []Log{
		{LevelLog, `a 1 {"b":2} [3]`},
		{LevelInfo, "i"},
		{LevelWarn, "w"},
		{LevelError, "e"},
		{LevelDebug, "d"},
	}
	if !slices.Equal(r.Logs, want) {
		t.Errorf("Logs = %+v", r.Logs)
	}
}

func TestALevelAScriptMadeUpIsLog(t *testing.T) {
	r := Run(context.Background(), `__log('shout', 'x')`, after())
	if len(r.Logs) != 1 || r.Logs[0] != (Log{LevelLog, "x"}) {
		t.Errorf("Logs = %+v", r.Logs)
	}
}

func TestLogsAreCapped(t *testing.T) {
	r := Run(context.Background(), `for (let i = 0; i < 5000; i++) console.log(i);`, after())
	if len(r.Logs) != MaxLogs {
		t.Errorf("%d logs", len(r.Logs))
	}
}

func TestNothingToReachOutside(t *testing.T) {
	passes(t, after(), `wa.test('x', () => {
		wa.expect(typeof fetch).toBe('undefined');
		wa.expect(typeof require).toBe('undefined');
		wa.expect(typeof XMLHttpRequest).toBe('undefined');
	});`)
	r := Run(context.Background(), `pm.sendRequest('https://a.test', () => {});`, after())
	if !strings.Contains(r.Error, "not supported") {
		t.Errorf("Error = %q", r.Error)
	}
}

func TestEndlessLoopIsStopped(t *testing.T) {
	// the test ends the run, and the tests of a script after it are not run
	r := run(context.Background(), `wa.test('loops', () => { while (true) {} }); wa.test('never', () => {});`, after(), 100*time.Millisecond)
	if !strings.Contains(r.Error, "was stopped") || len(r.Tests) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestCancellingStopsAScriptAtOnce(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	r := Run(ctx, `while (true) {}`, after())
	if took := time.Since(start); took > time.Second {
		t.Errorf("stopped after %s", took)
	}
	if !strings.Contains(r.Error, "cancelled") {
		t.Errorf("Error = %q", r.Error)
	}
}

func TestPostmanResponse(t *testing.T) {
	passes(t, after(), `
		pm.test('values', () => {
			pm.expect(pm.response.code).to.equal(200);
			pm.expect(pm.response.status).to.equal('OK');
			pm.expect(pm.response.reason()).to.equal('OK');
			pm.expect(pm.response.responseTime).to.be.below(200);
			pm.expect(pm.response.responseSize).to.equal(48);
			pm.expect(pm.response.json().name).to.eql('Ada');
			pm.expect(pm.response.text()).to.include('Ada');
			pm.expect(pm.response.headers.get('Content-Type')).to.include('json');
			pm.expect(pm.response.headers.has('x-tag')).to.be.true;
			pm.expect(pm.response.headers.toObject()['Content-Type']).to.equal('application/json');
		});
		pm.test('status helpers', () => {
			pm.response.to.have.status(200);
			pm.response.to.have.status('OK');
			pm.response.to.be.ok;
			pm.response.to.be.success;
			pm.response.to.not.be.error;
			pm.response.to.have.header('content-type');
			pm.response.to.have.header('Content-Type', 'application/json');
			pm.response.to.be.json;
			pm.response.to.be.withBody;
			pm.response.to.have.jsonBody('n.deep', 1);
			pm.response.to.have.body(/Ada/);
		});
	`)
	r := Run(context.Background(), `
		pm.test('wrong status', () => pm.response.to.have.status(201));
		pm.test('not an error', () => pm.response.to.be.error);
		pm.test('missing header', () => pm.response.to.have.header('X-Missing'));
	`, after())
	for _, test := range r.Tests {
		if test.Passed || test.Error == "" {
			t.Errorf("%+v", test)
		}
	}
}

func TestCookies(t *testing.T) {
	passes(t, after(), `
		wa.test('cookies', () => {
			wa.expect(pm.cookies.get('session')).to.equal('abc');
			wa.expect(pm.cookies.has('session')).to.be.true;
			wa.expect(pm.cookies.has('gone')).to.be.false; // the server removed it
			wa.expect(wa.response.cookies.get('session')).to.equal('abc');
			wa.expect(pm.response.cookies.toObject()).to.eql({session: 'abc'});
			wa.expect(pm.cookies.get('nothing')).to.be.undefined;
		});
	`)
}

func TestRequest(t *testing.T) {
	passes(t, after(), `
		wa.test('request', () => {
			wa.expect(pm.request.method).to.equal('POST');
			wa.expect(pm.request.url.toString()).to.equal('https://a.test/users?page=2');
			wa.expect(pm.request.url.host).to.equal('a.test');
			wa.expect(pm.request.url.path).to.equal('/users');
			wa.expect(pm.request.url.query).to.equal('page=2');
			wa.expect(pm.request.headers.get('accept')).to.equal('*/*');
			wa.expect(pm.request.body.raw).to.equal('{"q":1}');
			wa.expect(wa.request.method).to.equal('POST');
			wa.expect(pm.info.eventName).to.equal('test');
		});
	`)
}

func TestReadingVariables(t *testing.T) {
	passes(t, after(), `
		wa.test('scopes', () => {
			wa.expect(pm.environment.get('base')).to.equal('https://a.test');
			wa.expect(pm.collectionVariables.get('c')).to.equal('from collection');
			wa.expect(pm.globals.get('g')).to.equal('from globals');
			wa.expect(pm.environment.has('base')).to.be.true;
			wa.expect(pm.environment.get('nothing')).to.be.undefined;
			wa.expect(pm.environment.toObject()).to.eql({base: 'https://a.test', token: 't1'});
		});
		wa.test('the most specific wins', () => {
			wa.expect(pm.variables.get('token')).to.equal('t1'); // the environment beats the global one
			wa.expect(pm.variables.get('g')).to.equal('from globals');
			pm.variables.set('token', 'local');
			wa.expect(pm.variables.get('token')).to.equal('local');
			wa.expect(pm.variables.replaceIn('{{base}}/{{token}}/{{missing}}')).to.equal('https://a.test/local/{{missing}}');
			wa.expect(wa.variables.get('c')).to.equal('from collection');
		});
	`)
}

func TestSettingVariables(t *testing.T) {
	r := passes(t, after(), `
		wa.test('set', () => {
			pm.environment.set('token', 't2');
			pm.environment.set('count', 5);
			pm.environment.set('obj', {a: 1});
			pm.environment.unset('base');
			pm.collectionVariables.set('c', 'changed');
			pm.globals.set('fresh', 'yes');
			pm.variables.set('only-here', '1');
			wa.expect(pm.environment.get('count')).to.equal('5');
		});
	`)
	env := r.Scopes.Environment
	if env["token"] != "t2" || env["count"] != "5" || env["obj"] != `{"a":1}` {
		t.Errorf("environment = %v", env)
	}
	if _, ok := env["base"]; ok {
		t.Errorf("base was kept: %v", env)
	}
	if r.Scopes.Collection["c"] != "changed" || r.Scopes.Globals["fresh"] != "yes" || r.Scopes.Local["only-here"] != "1" {
		t.Errorf("scopes = %+v", r.Scopes)
	}
	want := []Change{
		{Scope: "environment", Name: "base", Removed: true},
		{Scope: "environment", Name: "count"},
		{Scope: "environment", Name: "obj"},
		{Scope: "environment", Name: "token"},
		{Scope: "collection", Name: "c"},
		{Scope: "globals", Name: "fresh"},
	}
	if len(r.Changes) != len(want) {
		t.Fatalf("changes = %+v", r.Changes)
	}
	// sorted by name, set before removed
	for _, w := range want {
		found := false
		for _, c := range r.Changes {
			found = found || c == w
		}
		if !found {
			t.Errorf("no change %+v in %+v", w, r.Changes)
		}
	}
	// the caller's maps are not touched
	if in := after(); in.Scopes.Environment["token"] != "t1" {
		t.Errorf("input was changed")
	}
}

func TestSettingToTheSameValueIsNoChange(t *testing.T) {
	r := passes(t, after(), `wa.test('x', () => { pm.environment.set('token', 't1'); });`)
	if len(r.Changes) != 0 {
		t.Errorf("changes = %+v", r.Changes)
	}
}

func TestClear(t *testing.T) {
	r := passes(t, after(), `wa.test('x', () => { pm.environment.clear(); wa.expect(pm.environment.toObject()).to.eql({}); });`)
	if len(r.Scopes.Environment) != 0 || len(r.Changes) != 2 {
		t.Errorf("%+v", r)
	}
}

func TestNoEnvironmentToSaveTo(t *testing.T) {
	in := after()
	in.HasEnvironment = false
	r := Run(context.Background(), `wa.test('x', () => { pm.environment.set('a', '1'); });`, in)
	if r.Tests[0].Passed || !strings.Contains(r.Tests[0].Error, "nowhere to save") {
		t.Errorf("%+v", r.Tests)
	}
	// reading, and the other scopes, are fine
	passes(t, in, `wa.test('x', () => { pm.globals.set('a', '1'); wa.expect(pm.environment.get('token')).to.equal('t1'); });`)
}

func TestLimitsOnVariables(t *testing.T) {
	r := Run(context.Background(), `pm.globals.set('big', 'x'.repeat(`+"2000000"+`));`, after())
	if !strings.Contains(r.Error, "longer than") {
		t.Errorf("Error = %q", r.Error)
	}
	r = Run(context.Background(), `for (let i = 0; i < 3000; i++) pm.globals.set('v' + i, '1');`, after())
	if !strings.Contains(r.Error, "no more than") {
		t.Errorf("Error = %q", r.Error)
	}
}

func TestBeforeScript(t *testing.T) {
	r := Run(context.Background(), `
		pm.environment.set('token', 'made-up');
		pm.variables.set('stamp', '123');
		console.log(pm.request.method, pm.request.url.toString());
		console.log(pm.info.eventName);
	`, before())
	if r.Error != "" || r.Scopes.Environment["token"] != "made-up" || r.Scopes.Local["stamp"] != "123" {
		t.Errorf("%+v", r)
	}
	if len(r.Logs) != 2 || r.Logs[0].Text != "POST https://a.test/users?page=2" || r.Logs[1].Text != "prerequest" {
		t.Errorf("logs = %q", r.Logs)
	}
}

func TestNoResponseBeforeTheRequest(t *testing.T) {
	r := Run(context.Background(), `console.log(wa.response.status);`, before())
	if !strings.Contains(r.Error, "no response yet") {
		t.Errorf("Error = %q", r.Error)
	}
	r = Run(context.Background(), `console.log(pm.response.code);`, before())
	if !strings.Contains(r.Error, "no response yet") {
		t.Errorf("Error = %q", r.Error)
	}
	// the rest is there
	if r := Run(context.Background(), `pm.environment.set('a', '1');`, before()); r.Error != "" {
		t.Errorf("Error = %q", r.Error)
	}
}

func TestLocalVariablesCarryOver(t *testing.T) {
	first := Run(context.Background(), `pm.variables.set('stamp', '123');`, before())
	in := after()
	in.Scopes.Local = first.Scopes.Local
	passes(t, in, `wa.test('x', () => wa.expect(pm.variables.get('stamp')).to.equal('123'));`)
}

func TestOnlyWaPmAndConsoleAreGlobal(t *testing.T) {
	passes(t, after(), `wa.test('names', () => {
		['test', 'expect', 'response', 'request', 'variables', 'environment', 'globals', 'cookies'].forEach((name) => {
			wa.expect(typeof globalThis[name]).to.equal('undefined');
		});
		wa.expect(typeof console.log).to.equal('function');
		wa.expect(typeof wa).to.equal('object');
		wa.expect(typeof pm).to.equal('object');
	});`)
}

func TestWaAndPmShareState(t *testing.T) {
	r := passes(t, after(), `
		wa.environment.set('from-wa', '1');
		pm.environment.set('from-pm', '2');
		wa.test('shared', () => {
			wa.expect(pm.environment.get('from-wa')).to.equal('1');
			wa.expect(wa.environment.get('from-pm')).to.equal('2');
		});
		pm.test('both run', () => {});
	`)
	if r.Scopes.Environment["from-wa"] != "1" || r.Scopes.Environment["from-pm"] != "2" || len(r.Tests) != 2 {
		t.Errorf("%+v", r)
	}
}

func TestWaResponseChecks(t *testing.T) {
	passes(t, after(), `
		wa.test('checks', () => {
			wa.response.to.have.status(200);
			wa.response.to.be.ok;
			wa.response.to.not.be.error;
			wa.response.to.have.header('content-type', 'application/json');
			wa.response.to.have.jsonBody('name', 'Ada');
			wa.expect(wa.response.text()).to.include('Ada');
			wa.expect(wa.response.status).to.equal(200);
			wa.expect(wa.response.cookies.get('session')).to.equal('abc');
			wa.expect(wa.request.headers.get('accept')).to.equal('*/*');
			wa.expect(wa.info.eventName).to.equal('test');
		});
	`)
	r := Run(context.Background(), `wa.test('x', () => wa.response.to.have.status(404));`, after())
	if r.Tests[0].Passed || !strings.Contains(r.Tests[0].Error, "have the status 404") {
		t.Errorf("%+v", r.Tests)
	}
}

// truncated is a response whose Body holds only the start of a body of size bytes.
func truncated(size int64) Input {
	in := after()
	in.Response.Body = `{"part`
	in.Response.Size = size
	in.Response.Shown = int64(len(in.Response.Body))
	return in
}

func TestReadsTheWholeBodyOnlyWhenAskedFor(t *testing.T) {
	in := truncated(6 << 20)
	reads := 0
	in.ReadBody = func() (string, error) {
		reads++
		return `{"name":"whole"}`, nil
	}
	passes(t, in, `wa.test('status', () => wa.expect(wa.response.status).to.equal(200));`)
	if reads != 0 {
		t.Errorf("read %d times for a script that never asked", reads)
	}
	passes(t, in, `wa.test('body', () => {
		wa.expect(wa.response.json().name).to.equal('whole');
		wa.expect(pm.response.text()).to.include('whole');
		wa.expect(wa.response.body).to.include('whole');
	});`)
	if reads != 1 {
		t.Errorf("read %d times, not once", reads)
	}
}

func TestSaysWhyABodyCannotBeRead(t *testing.T) {
	large := truncated(48 << 20)
	large.ReadBody = func() (string, error) { t.Error("read a body over the limit"); return "", nil }
	unkept := truncated(6 << 20)
	failing := truncated(6 << 20)
	failing.ReadBody = func() (string, error) { return "", errors.New("that body is no longer kept") }
	for in, want := range map[*Input]string{
		&large:   "The body is 48.0 MB; a script reads at most 10.0 MB.",
		&unkept:  "Only the first 0.0 MB of the 6.0 MB body was kept, so a script cannot read it.",
		&failing: "The body could not be read: that body is no longer kept.",
	} {
		r := Run(context.Background(), `wa.response.json();`, *in)
		if !strings.Contains(r.Error, want) {
			t.Errorf("Error = %q, want %q", r.Error, want)
		}
		// a script that reads no body still runs
		passes(t, *in, `wa.test('status', () => wa.response.to.have.status(200));`)
	}
}
