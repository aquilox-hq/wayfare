package agents

// scriptGuide tells an agent how to write scripts: the parts of the app's own
// guide (ScriptGuide.tsx) that it needs.
const scriptGuide = "# Scripts\n" + `
A request has two scripts in JavaScript: beforeScript runs before it is sent, and testsScript on its response.
They can read the request and the response and change variables, and nothing else: no network, no files, no await. Each is stopped after 5 seconds. If the before script fails, nothing is sent.

## Tests

wa.test('status is 200', () => {
  wa.expect(wa.response.status).to.equal(200);
});

A test fails when its function throws, which a failed check does. A 4xx or 5xx status alone is not a failure, so test the status.

## The response

wa.response.status, .statusText, .time (ms), .size (bytes), .body (text), .json()
wa.response.headers.get('content-type'), wa.response.cookies.get('session')
wa.response.to.have.status(200), .to.be.ok, .to.have.header('content-type'), .to.have.jsonBody('user.id', 1)

## Checks

wa.expect(x) .to.equal(1) .to.eql({a: 1}) .to.be.a('string') .to.be.oneOf([1, 2]) .to.be.true .to.be.null .to.exist
wa.expect(list) .to.have.lengthOf(3) .to.be.empty .to.include('a')
wa.expect(n) .to.be.above(1) .to.be.below(9) .to.be.within(1, 9)
wa.expect(o) .to.have.property('id') .to.have.nested.property('a.b', 1) .to.have.all.keys('a', 'b')
wa.expect(text) .to.match(/^ok/)
Put .not before a check for the opposite.

## Variables

wa.environment, wa.collectionVariables and wa.globals each have get(name), set(name, value), has(name), unset(name).
wa.variables.set(name, value) lasts for one send; wa.variables.get(name) looks in all of them.
wa.environment.set needs an environment, and saves the value in it. In a run, the value is there for the next requests, but it is saved only if run_collection is given keepVariables. The others last until Wayfare closes.
A request uses a variable as {{name}}.

Keep the token of a login for the next requests, in the login's testsScript:

const login = wa.response.json();
wa.environment.set('token', login.token);
wa.test('logged in', () => wa.expect(login.token).to.be.a('string'));

Make the variable a secret first, with set_variables, so that it is stored encrypted.

Postman's pm.test, pm.expect, pm.response, pm.environment and the like work too, but not pm.sendRequest or require.
`
