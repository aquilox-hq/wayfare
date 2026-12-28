# Write scripts

A script is a few lines of JavaScript that belong to a request. With one you can test a response, keep a value from it for the next request, or prepare a value before a request is sent.

This guide teaches scripts by example. The list of everything a script can use is in the app: open a request's Scripts tab and press the book, Writing scripts, at the bottom right of the editor.

- [Your first test](#your-first-test)
- [Before and after](#before-and-after)
- [Test a response](#test-a-response)
- [Use variables](#use-variables)
- [Prepare a request](#prepare-a-request)
- [See what a script does](#see-what-a-script-does)
- [Run the tests together](#run-the-tests-together)
- [Scripts from Postman](#scripts-from-postman)
- [What a script cannot do](#what-a-script-cannot-do)
- [When something goes wrong](#when-something-goes-wrong)

## Your first test

1. Open a request, and then its **Scripts** tab.
2. Choose **After response**, and type this:

```js
wa.test('status is 200', () => {
  wa.expect(wa.response.status).to.equal(200);
});
```

3. Press **Send**. The **Tests** tab of the response shows whether the test passed.

A test has a name and a function. It passes unless something in the function fails. `wa.expect(...)` takes a value, and what follows says what the value should be. Everything a script uses starts with `wa`.

## Before and after

A request has two scripts:

| Script | When it runs | What it is for |
|---|---|---|
| Before request | before the request is sent | preparing values that the request uses |
| After response | when the response has arrived | testing the response, and keeping values from it |

The scripts are saved with the request, in its file. If the Before script fails, the request is not sent.

## Test a response

The examples in this part are After response scripts.

### Values in a JSON body

The server answers:

```json
{"id": 7, "name": "Ada", "email": "ada@example.com", "roles": ["admin", "editor"]}
```

Read the body once, at the top, and use it in each test:

```js
const user = wa.response.json();

wa.test('has the right user', () => {
  wa.expect(user.id).to.equal(7);
  wa.expect(user.name).to.be.a('string');
  wa.expect(user.email).to.match(/@example\.com$/);
});

wa.test('is an admin', () => {
  wa.expect(user.roles).to.include('admin');
});
```

The first check that fails ends its test, and the other tests still run. So give each thing you want to know a test of its own.

`wa.response.json()` fails if the body is not JSON. Outside a test, as here, that stops the script. Put it inside a test if the other tests should run anyway.

### Every item of a list

The server answers:

```json
{"items": [{"id": 1, "price": 9.5}, {"id": 2, "price": 20}], "total": 2}
```

```js
const {items, total} = wa.response.json();

wa.test('has as many items as it says', () => {
  wa.expect(items).to.have.lengthOf(total);
});

wa.test('each item has an id and a price', () => {
  items.forEach((item) => {
    wa.expect(item).to.have.all.keys('id', 'price');
    wa.expect(item.price).to.be.above(0);
  });
});
```

### Headers and time

```js
wa.test('is JSON', () => {
  wa.expect(wa.response.headers.get('Content-Type')).to.include('application/json');
});

wa.test('answers within a second', () => {
  wa.expect(wa.response.time).to.be.below(1000);
});
```

The time is in milliseconds.

### An error you expect

A test can also check that a server refuses something. This one passes when the server answers 404:

```js
wa.test('a deleted user is gone', () => {
  wa.response.to.have.status(404);
  wa.expect(wa.response.text()).to.include('not found');
});
```

## Use variables

A script can read and set variables, and a request uses one as `{{name}}`, in its URL, headers, body or sign-in. There are four sets. They differ in how long a value lasts:

| Set | How long a value lasts |
|---|---|
| `wa.environment` | saved in the environment in use, so it is still there after a restart |
| `wa.collectionVariables` | until Wayfare closes, for this collection |
| `wa.globals` | until Wayfare closes, for every collection |
| `wa.variables` | for this send only |

`wa.variables.get('name')` looks in all four: first the values of this send, then the environment, the collection and the globals. A value is always kept as text.

### Keep a token after signing in

This is the most common script. The sign-in request answers:

```json
{"token": "eyJhbGciOi", "expiresIn": 3600}
```

Its After response script saves the token:

```js
const login = wa.response.json();

wa.test('signed in', () => {
  wa.response.to.have.status(200);
  wa.expect(login.token).to.be.a('string');
});

wa.environment.set('token', login.token);
```

In the other requests, open Auth, choose the bearer token, and write `{{token}}`. After you send the sign-in request, they all use the new token.

This needs an environment to be in use. Add `token` to it beforehand and mark it as Secret, so that its value is encrypted on disk and hidden on screen.

### Pass an id to the next request

A request that creates something answers with its id:

```json
{"id": 42, "title": "Buy milk"}
```

```js
wa.test('created', () => {
  wa.response.to.have.status(201);
});

wa.collectionVariables.set('taskId', wa.response.json().id);
```

The next request can then use `{{baseUrl}}/tasks/{{taskId}}` as its URL.

## Prepare a request

The examples in this part are Before request scripts. A script cannot change the request itself, so it sets a variable that the request uses.

### A new value for each send

```js
// Before request
const now = Date.now();

wa.variables.set('email', `test-${now}@example.com`);
wa.variables.set('sentAt', new Date(now).toISOString());
```

In the request's body, write `{{email}}` and `{{sentAt}}`.

### Stop if something is missing

An error in this script stops the send, which is useful when a request makes no sense without a value:

```js
// Before request
if (!wa.variables.has('token')) {
  throw new Error('Send the sign-in request first.');
}
```

## See what a script does

Write a value with `console.log`:

```js
const body = wa.response.json();

console.log('The server sent', body);
```

The line is shown on the response's Tests tab, together with the variables that the script changed. The console, under the work area, keeps the lines of every send until Wayfare closes.

To leave a test out for now, change `wa.test` to `wa.test.skip`. It is still listed, but does not run.

## Run the tests together

Tests are most useful when they run together. Right-click a folder and choose Run Folder, or run the whole collection. The requests are sent in order, and a variable that one sets is there for the next. So a sign-in request at the top can give its token to all the others.

`wayfare-cli` does the same in a terminal or a pipeline, and its exit code says whether every test passed. [Run collections from the command line](cli.md) is its guide.

## Scripts from Postman

Postman's scripts run as they are, as `pm.test`, `pm.expect`, `pm.response` and the variables work here too. These parts do not:

- `pm.sendRequest` and `require()` fail, as a script cannot send requests or load libraries.
- `pm.setNextRequest` does nothing. A run keeps its order.
- Scripts of folders and collections are not run, only those of requests.

A script that uses `wa` runs only in Wayfare. Use `pm` in one that must run in Postman too.

## What a script cannot do

- It has no network and no files, so a script that you import cannot send your data anywhere by itself. It can still change your variables, such as a base URL. The Tests tab lists each one that it changed.
- It cannot wait: promises, `await` and timers are not supported.
- It is stopped after 5 seconds.
- It can read a response of up to 10 MB. Reading a longer one fails the script, though its status and headers can still be tested.

## When something goes wrong

| What you see | What to do |
|---|---|
| A test fails with "expected 201 to equal 200" | The first number is what the server sent, and the second is what the test asked for. Correct whichever is wrong. |
| "No environment is chosen…" | Choose an environment, or use `wa.collectionVariables`. |
| "There is no response yet…" | The script reads the response in Before request. Move it to After response. |
| A request says that a variable has no value | Send the request that sets it first. Collection and global variables are gone after a restart. |
| "The script ran for more than 5s…" | Look for a loop that never ends. |
