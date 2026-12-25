# Run collections from the command line

`wayfare-cli` runs a collection that you saved in Wayfare, without opening the app. It sends the requests in order, runs their tests, and ends with an exit code that says whether all of them passed. So a pipeline, such as GitHub Actions, can stop a release when your API breaks.

This guide goes from the first run on your computer to a pipeline with secrets and reports. The later parts are for looking things up: every flag, every exit code, and what each error means.

- [Install](#install)
- [Your first run](#your-first-run)
- [What passes and what fails](#what-passes-and-what-fails)
- [Put the collection in your repository](#put-the-collection-in-your-repository)
- [Variables and secrets](#variables-and-secrets)
- [Sign-in](#sign-in)
- [Order, folders and repeats](#order-folders-and-repeats)
- [Reports](#reports)
- [Use it in a pipeline](#use-it-in-a-pipeline)
- [Flags](#flags)
- [Exit codes](#exit-codes)
- [How it differs from the app](#how-it-differs-from-the-app)
- [Security](#security)
- [When something goes wrong](#when-something-goes-wrong)

## Install

**On your own computer**, a released version of the app installs it the first time it runs. It goes into a folder of yours, so no password is needed:

| System | Where it goes |
|---|---|
| macOS, Linux | `~/.local/bin/wayfare-cli` |
| Windows | `%LocalAppData%\Programs\wayfare-cli\wayfare-cli.exe` |

To use it by its name, open Settings (⌘/Ctrl ,) → Extensions → Command line tool, press Add to terminal, and open a new terminal. On macOS and Linux, this adds a line to the file that your shell reads as it starts, such as `~/.zshrc`, under a comment that says it came from Wayfare. The page shows the line and the file first. It knows zsh, bash and fish; for another shell, put the folder on your `PATH` yourself. On Windows, it adds the folder to your `PATH`. If the folder is on your `PATH` already, there is no such button.

When you update the app, it updates the tool too, the next time it starts.

Remove, on the same page, deletes the tool, and the app does not bring it back until you press Install, which needs no internet. Remove also takes the folder off your `PATH`, unless other programs in `~/.local/bin` still need it there. If the app finds a `wayfare-cli` there that it did not install, it leaves it alone. Deleting the app does not delete the tool, so remove it first.

**In a pipeline**, or without the app, download it yourself. `wayfare-cli` is one file, and needs nothing else installed. Get it from the [Releases page](https://github.com/aquilox-hq/wayfare/releases), from a release that lists it:

| System | Download |
|---|---|
| Linux, Intel or AMD | `wayfare-cli-<version>-linux-amd64.tar.gz` |
| Linux, ARM | `wayfare-cli-<version>-linux-arm64.tar.gz` |
| macOS, Apple silicon | `wayfare-cli-<version>-macos-arm64.tar.gz` |
| Windows, 64-bit | `wayfare-cli-<version>-windows-x64.zip` |

Unpack it and check that it runs:

```sh
tar -xzf wayfare-cli-<version>-macos-arm64.tar.gz
./wayfare-cli --version
```

The command is not signed. If macOS refuses to open a copy that you downloaded in a browser yourself, remove the mark that the browser put on it:

```sh
xattr -d com.apple.quarantine wayfare-cli
```

You can also build it from the source, with Go installed:

```sh
go build -o bin/wayfare-cli ./cmd/wayfare-cli
```

The examples below write `wayfare-cli`, as if it is in a folder on your `PATH`. If it is not, write where it is, such as `./wayfare-cli`.

## Your first run

Give the command the name of a collection in the app. For one called Shop:

```sh
wayfare-cli run Shop
```

If there is a space in the name, put it in quotes: `wayfare-cli run "My Shop"`.

A collection is a folder of files, one for each request, so you can give the path of its folder instead, as a pipeline does. If there is a file or folder of that name where you are, it is used, not the app's collection. The app keeps yours here:

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/wayfare/collections` |
| Windows | `%AppData%\wayfare\collections` |
| Linux | `~/.config/wayfare/collections` |

You can also run a **file that Wayfare or Postman exported**, which holds a whole collection:

```sh
wayfare-cli run shop.json
```

The file is a copy, so export it again after you change the collection. Like an import into the app, it brings no typed secrets, no files to upload and no scripts of Postman's folders; the command warns you of what was left out. OpenAPI and Bruno files do not run here: import them into the app first.

This sends real requests, so start with a collection that is safe to run. If its requests use `{{variables}}`, give their values too, as [Variables and secrets](#variables-and-secrets) explains.

The output has a line for each request, and a summary:

```
Shop   3 requests

  ✓ passed  POST    01 Log in      200      2 ms   1 of 1 test
  ✗ failed  POST    Create a user  500      1 ms   0 of 1 test
      - status is 201: expected 500 to equal 201
  ✓ passed  GET     List users     200      1 ms   2 of 2 tests

2 passed, 1 failed. 3 of 4 tests passed. 0.0 s
Report: /tmp/wayfare-cli-shop-1234567890.json
```

Each line shows the method, the name, the status, the time, and how many tests passed. Under a failed request is the reason. The last line says where the [report](#reports) is. `--quiet` prints only the requests that failed and the summary, and `--verbose` adds each test, the size of the response and where the time went.

## What passes and what fails

A request **fails** when:

- it could not be sent, or no complete answer came: the server is down, the time limit passed, or a variable has no value
- one of its scripts stopped with an error
- one of its tests failed

A status such as 404 or 500 is **not** a failure by itself, because a test may expect one. A request with no tests passes whatever the server answers, and its line says "no tests". So give each request that matters at least one test, on its Tests script in the app:

```js
wa.test("status is 200", () => wa.expect(wa.response.status).to.equal(200));
```

## Put the collection in your repository

A pipeline needs the collection's files, so keep them with your code. There are two ways:

- **Copy the collection's folder** into your repository, such as to `api-tests/`. Copy it again after you change it in the app.
- **Make the collection's folder a Git repository of its own**, and check it out in the pipeline. The app follows changes to its files, such as those of a `git pull`.

Copy the whole folder, including the hidden `.folder.yaml` files. They hold the sign-in that requests take from their folder or collection.

The files are safe to commit in one way: the app never writes a typed token, password or key to them. A URL, a header or a body is saved as you typed it, so look for secrets there first.

## Variables and secrets

Requests often hold variables, such as `{{baseUrl}}/users`. In the app, their values come from the environment in use. The command does not know which one that is, so you give the values in one or more of these ways:

| Way | Use it for |
|---|---|
| `--env staging.yaml` or `--env Staging` | many values that are not secret |
| `--var name=value` | one value that is not secret, such as an address |
| `--var-env name=VAR` | a secret |

**An environment** is given by its file or its name. A file at that path comes first. If there is none, the name is looked for in the exported file that you run, and then in the app. An environment that Postman exported, a `.json` file, works too. A Wayfare export leaves out the values marked Secret, so give those with `--var-env`.

**An environment's file** is one that the app wrote, in the `environments` folder beside `collections`. You can also write one by hand:

```yaml
version: 1
name: Staging
variables:
  - key: baseUrl
    value: https://staging.example.com
```

The app keeps the values in this file as plain text, also those marked Secret. Take the secrets out before you commit it.

**A secret** should not be in the command itself, as other programs and logs can show it. `--var-env` reads it from an environment variable of your shell, and you give only that variable's name:

```sh
export API_PASSWORD='…'
wayfare-cli run --env staging.yaml --var-env password=API_PASSWORD ./api-tests
```

This sets `{{password}}` to the value of `API_PASSWORD`. Write the name without a `$`. If the variable is not set, or is empty, nothing is sent and the exit code is 2.

`--var` and `--var-env` win over the environment. If a name is given twice, the last one wins.

**Scripts** can set variables too. What a script sets is there for the requests after it, and is gone when the run ends. Your files never change.

## Sign-in

The command signs in as the app does: with a bearer token, Basic auth, an API key or OAuth 2.0 client credentials, set on the request or taken from its folder or collection.

As a typed secret is never saved, a collection that has one signs in with nothing when it runs here. The command then warns you, and sends the request anyway, because a test may expect a 401:

```
Warning: List users sends a bearer token, and has none. A typed secret is not saved: use a {{variable}}, and set it with --var-env.
```

To fix it, open the request in the app, write a variable such as `{{token}}` in the field, and save.

If your API gives a token when you log in, let the first request get it. In its Tests script:

```js
wa.environment.set("token", wa.response.json().token);
```

The requests after it can then use `{{token}}`. Cookies also go from one request to the next.

## Order, folders and repeats

Requests run in the order of their names: first those outside any folder, and then those of each folder, the folders by name too. The order that you drag them into in the app's runner is not saved. So start the names with numbers when the order matters, such as "01 Log in".

`--folder Users` runs only that folder. Requests outside it do not run, so a login at the top of the collection does not run either. Put a login in the folder too, or give the token with `--var-env`.

`--iterations 5` goes through the requests five times, and `--delay 200` waits 200 ms after each request. `--bail` stops at the first failure, and counts the rest as "not run".

## Reports

Every run writes a file with the results. `--output`, or `-o`, says where, and the ending of the name says in which format. Give it twice for both:

```sh
wayfare-cli run -o report.xml -o report.json ./api-tests
```

- **`.xml`** is JUnit XML, a format that most CI servers can show. Each request is a suite, and each test is a case in it. A request with no tests, or one that did not reach them, is a case itself.
- **`.json`** is the whole run, for a program of your own: the summary, and for each request its status, time, size and tests. Its `number` is always 0, as only the app numbers its runs.

Without `--output`, the report is a JSON file in the system's temporary folder, and the last line of the output says where. Only you can read it, and your system deletes it in time. If it cannot be written, you get a warning, and the exit code stays as it was.

With `--output`, the folder of the report must exist. A report from before is written over. A run that is stopped still writes its report, with the requests that did not run marked as skipped in JUnit and `notRun` in JSON.

## Use it in a pipeline

The examples need three things: the collection in `api-tests/` in your repository, an address to test, and a secret called `API_PASSWORD` in your CI server's settings. Set `VERSION` to a release that has `wayfare-cli`.

### GitHub Actions

```yaml
name: API tests
on: [push]

jobs:
  api:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Install wayfare-cli
        env:
          VERSION: v1.0.0-beta.2
        run: |
          curl --fail --location "https://github.com/aquilox-hq/wayfare/releases/download/$VERSION/wayfare-cli-$VERSION-linux-amd64.tar.gz" | tar -xz -C "$RUNNER_TEMP" wayfare-cli
      - name: Test the API
        env:
          API_PASSWORD: ${{ secrets.API_PASSWORD }}
        run: |
          "$RUNNER_TEMP/wayfare-cli" run --var baseUrl=https://staging.example.com --var-env password=API_PASSWORD -o report.xml ./api-tests
      - uses: actions/upload-artifact@v7
        if: always() # keep the report of a failed run too
        with:
          name: api-report
          path: report.xml
```

### GitLab CI

GitLab shows a JUnit report in the merge request.

```yaml
api-tests:
  image: debian:stable-slim
  variables:
    VERSION: v1.0.0-beta.2
  before_script:
    - apt-get update && apt-get install -y curl ca-certificates
    - curl --fail --location "https://github.com/aquilox-hq/wayfare/releases/download/$VERSION/wayfare-cli-$VERSION-linux-amd64.tar.gz" | tar -xz -C /usr/local/bin wayfare-cli
  script:
    - wayfare-cli run --var baseUrl=https://staging.example.com --var-env password=API_PASSWORD -o report.xml ./api-tests
  artifacts:
    when: always
    reports:
      junit: report.xml
```

On any other CI server, do the same: download the file, run it, and let its exit code decide.

## Flags

```
wayfare-cli run [flags] <collection>
```

The collection is the path of its folder or of a file that Wayfare or Postman exported, or its name in the app. The flags may stand before or after it.

| Flag | What it does | Default |
|---|---|---|
| `--folder <name>` | Runs one folder of the collection. | the whole collection |
| `-e`, `--env <file or name>` | Takes variables from an environment: its file, or its name in the app or in the exported file. | none |
| `--var name=value` | Sets a variable. May be repeated. | |
| `--var-env name=VAR` | Sets a variable from the shell's variable `VAR`. May be repeated. | |
| `--iterations <n>` | Goes through the requests `n` times, up to 1,000. | 1 |
| `--delay <ms>` | Waits after each request, up to an hour (3,600,000). | 0 |
| `--bail` | Stops at the first failure. | off |
| `--timeout <s>` | The time limit of each request in seconds, up to 3,600. 0 is no limit. | 30 |
| `--retries <n>` | Sends a request again, up to 5 times, a second apart, if no complete response came or the status is 429, 502, 503 or 504. A POST may then run twice. | 0 |
| `--no-redirects` | Takes a redirect as the response, and does not follow it. | off |
| `--insecure` | Does not check TLS certificates, for a test server with one of its own. | off |
| `-o`, `--output <file>` | Writes the report to a file, `.json` or, for JUnit, `.xml`. May be repeated. | a temporary file |
| `-q`, `--quiet` | Prints only the requests that failed, and the summary. | off |
| `-v`, `--verbose` | Also prints each test, the size of the response and where the time went. | off |

A run can send at most 5,000 requests, iterations included.

`wayfare-cli help` prints the flags, and `wayfare-cli --version` prints the version.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Every request passed. |
| 1 | At least one request failed: it was not sent, or a script or a test failed. |
| 2 | The run could not start, was stopped before its end (as with Ctrl C), or a report asked for with `--output` could not be written. |

A pipeline takes anything but 0 as a failure. The difference helps you: 1 is about your API or its tests, and 2 is about how the command was run.

## How it differs from the app

The command sends requests with the same code as the app, so the server gets the same. A few things around that differ:

- **Settings** are the app's defaults, not those you chose in the app, so every computer does the same: redirects are followed, cookies are kept for the run, nothing is retried, and certificates are checked.
- **Nothing is kept.** The run is not in the app's Test history or History, and no file changes apart from the report.
- **Script logs** (`console.log`) are not printed, not even with `--verbose`.
- **Files to upload** are saved in a request with their full path on the computer where you chose them. In a pipeline, the file must be at that same path.

As in the app, scripts cannot use `pm.sendRequest` or `require`.

## Security

The logs of a pipeline are often public, so the command never prints an address, a header, a body, the value of a variable or a script's logs. The reports leave them out too.

Two things can still show data. The message of a **failed test** may quote the response, such as `expected "amy@example.com" to equal "x"`, and so may a **script's error**. Both are printed and are in the reports.

The scripts of a collection run with your secrets. A script cannot read files or use the network by itself, but it can change a variable such as `baseUrl`, and so send the next request, with its token, to another server. Read the changes to a collection as you read changes to code, and do not give secrets to one that you do not trust.

## When something goes wrong

| Message | What to do |
|---|---|
| `give one collection, in quotes if there is a space in it` | Without quotes, `System Design` is two words. Write `"System Design"`. |
| `there is no file or folder "…", and no collection of that name in the app` | Check the name: on Linux, capital letters count. A path is looked for from the folder you are in. |
| `there is no file "…", and no environment of that name` | Check the name after `--env`: capital letters count. |
| `there are no requests in a folder "…"` | Check the name after `--folder`: capital letters count, and it is the name of the folder on disk. |
| `a folder inside a folder is not read; is this one collection?` | You gave the folder that holds all your collections. Give one of those inside it. |
| `could not read the whole collection: …` | The file that is named is broken, such as by a merge conflict, or is a YAML file that is not a request. Nothing was sent, as a missing test would look like a pass. |
| `--var-env …: the environment variable is not set, or is empty` | Set it, and give its name without a `$`. On GitHub, pull requests from forks do not get secrets. |
| `Variable has no value: {{…}}` | Give it with `--var`, `--var-env` or `--env`. If a login sets it, check that the login runs first, and that `--folder` does not leave it out. |
| `Could not connect`, `Server not found` | Check the address, and that the pipeline can reach the server. |
| `Request timed out` | Raise the limit with `--timeout`, or try again with `--retries`. |
| `Certificate not trusted` | For a test server with its own certificate, use `--insecure`. |

If a request passes in the app and fails here, look at the variables first: the app may use another environment. The app's console shows what it really sent.
