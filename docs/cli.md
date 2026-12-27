# Run collections from the command line

`wayfare-cli` runs a collection that you saved in Wayfare, without opening the app. It sends the requests in order, runs their tests, and tells you what failed. Use it in a terminal, or in a pipeline such as GitHub Actions, to stop a release when your API breaks.

- [Install](#install)
- [Run a collection](#run-a-collection)
- [Variables and secrets](#variables-and-secrets)
- [Reports](#reports)
- [Use it in a pipeline](#use-it-in-a-pipeline)
- [All flags](#all-flags)
- [When something goes wrong](#when-something-goes-wrong)

## Install

In the app, open Settings (⌘/Ctrl ,) → Extensions → Command line tool, and press Install. Then open a new terminal and check that it works:

```sh
wayfare-cli --version
```

You can update or uninstall it on the same page.

Without the app, or if the app is a Flatpak, which cannot install it, download the file for your system from the [Releases page](https://github.com/aquilox-hq/wayfare/releases) and unpack it. It needs nothing else installed. If macOS refuses to open it, run `xattr -d com.apple.quarantine wayfare-cli` once.

## Run a collection

Give the name of a collection in the app. Put it in quotes if there is a space in it:

```sh
wayfare-cli run "My Shop" --env Staging
```

This sends real requests, so start with a collection that is safe to run. You see a line for each request, and why it failed:

```
My Shop   3 requests

  ✓ passed  POST    01 Log in      200      2 ms   1 of 1 test
  ✗ failed  POST    Create a user  500      1 ms   0 of 1 test
      - status is 201: expected 500 to equal 201
  ✓ passed  GET     List users     200      1 ms   2 of 2 tests

2 passed, 1 failed. 3 of 4 tests passed. 0.0 s
Report: /tmp/wayfare-cli-my-shop-1234567890.json
```

The command does not find the collections of a Flatpak app by name. Give the collection's [folder](#use-it-in-a-pipeline) instead.

In place of a name, you can give a folder or a file:

| What you give | Example |
|---|---|
| A collection in the app | `wayfare-cli run "My Shop"` |
| A collection's folder, such as one in your repository | `wayfare-cli run ./api-tests` |
| A file that Wayfare or Postman exported | `wayfare-cli run shop.json` |

Good to know:

- **Give each request a test.** A status such as 404 or 500 is not a failure by itself, so a request with no tests passes whatever the server answers. In the app, write one in the request's Tests script:

  ```js
  wa.test("status is 200", () => wa.expect(wa.response.status).to.equal(200));
  ```

- **Requests run in the order of their names,** first those outside any folder. Start the names with numbers when the order matters, such as "01 Log in".
- **`--folder Users` runs only that folder.** A login outside it does not run.

## Variables and secrets

If your requests use variables, such as `{{baseUrl}}`, say where their values come from:

| For | Use |
|---|---|
| All the values of an environment | `--env Staging`, or its file: `--env staging.yaml` |
| One value | `--var baseUrl=https://staging.example.com` |
| A password, token or key | `--var-env password=API_PASSWORD` |

`--var-env` reads the secret from a variable of your shell, so that it is not in the command. Write that variable's name, without a `$`:

```sh
export API_PASSWORD='…'
wayfare-cli run "My Shop" --env Staging --var-env password=API_PASSWORD
```

A variable marked Secret is encrypted in its environment, and only the computer where you saved it can decrypt it. The command does so there; anywhere else, such as on a CI server, give its value with `--var-env`.

A token, password or key that you type in a request is not in its file, and the command does not use it. Write a variable such as `{{token}}` in that field instead, and save the request.

If your API gives you a token when you log in, keep it for the next requests in the login's Tests script:

```js
wa.environment.set("token", wa.response.json().token);
```

## Reports

Each run writes a report. Say where with `-o`; the ending of the name picks the format:

```sh
wayfare-cli run "My Shop" -o report.xml
```

Use `.xml` for JUnit, which most CI servers can show, or `.json` for a program of your own. Give `-o` twice for both. Without it, the report goes to a temporary file, and the last line says where.

## Use it in a pipeline

1. **Copy the collection's folder** into your repository, for example to `api-tests/`, with its hidden files. The app keeps your collections here:

   | System | Folder |
   |---|---|
   | macOS | `~/Library/Application Support/wayfare/collections` |
   | Windows | `%AppData%\wayfare\collections` |
   | Linux | `~/.config/wayfare/collections` |
   | Linux, as a Flatpak | `~/.var/app/com.aquilox.wayfare/config/wayfare/collections` |

2. **Look for secrets in it** before you commit. A URL, a header or a body is saved as you typed it. An environment's file, in the `environments` folder beside `collections`, holds its values as plain text, apart from those marked Secret, which are encrypted. Never copy `secrets.key`, the file beside that folder: it decrypts them.
3. **Add your secret** to your CI server's settings. In the examples, it is called `API_PASSWORD`.
4. **Add the job** below, with your own address.

The job fails when a request or a test fails. The command never prints addresses, headers, bodies or the values of variables, but the message of a failed test may quote the response.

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
          VERSION: v1.1.0-beta.2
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
    VERSION: v1.1.0-beta.2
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

### Big collections

The command sends one request after another. If a run takes too long, split it by folder, and let your CI server run the folders at the same time. On GitHub, change the job above like this:

```yaml
jobs:
  api:
    runs-on: ubuntu-latest
    strategy:
      fail-fast: false # let the other folders finish if one fails
      matrix:
        folder: [Users, Orders, Payments]
```

Then add `--folder "${{ matrix.folder }}"` to the `run` command, and name the report `api-report-${{ matrix.folder }}`, as each job needs a name of its own.

- **Put a login in each folder that needs one.** The jobs do not share tokens or cookies.
- **Keep every request in a folder, and every folder in the list.** One that is left out does not run, and nothing warns you.
- **Do not let two folders change the same data,** as they run at the same time.

One run can send at most 5,000 requests, repeats included.

## All flags

The flags may stand before or after the collection. `wayfare-cli help` lists them too.

| Flag | What it does |
|---|---|
| `--folder <name>` | Runs one folder of the collection. |
| `-e`, `--env <name or file>` | Takes variables from an environment. |
| `--var name=value` | Sets a variable. May be repeated. |
| `--var-env name=VAR` | Sets a variable from your shell's variable `VAR`. May be repeated. |
| `--iterations <n>` | Goes through the requests `n` times. |
| `--delay <ms>` | Waits after each request. |
| `--bail` | Stops at the first failure. |
| `--timeout <s>` | The time limit of a request in seconds. The default is 30; 0 is no limit. |
| `--retries <n>` | Tries again, up to 5 times, when no response came or the server was busy. A POST may then run twice. |
| `--no-redirects` | Does not follow redirects. |
| `--insecure` | Does not check TLS certificates, for a test server. |
| `-o`, `--output <file>` | Writes the report to a `.json` or `.xml` file. May be repeated. |
| `-q`, `--quiet` | Prints only what failed, and the summary. |
| `-v`, `--verbose` | Also prints each test, and where the time went. |

The command ends with one of these exit codes:

| Code | Meaning |
|---|---|
| 0 | Every request passed. |
| 1 | A request or a test failed. |
| 2 | The run could not start, was stopped, or could not write its report. |

## When something goes wrong

| Message | What to do |
|---|---|
| `give one collection, in quotes if there is a space in it` | Write `"My Shop"`, not `My Shop`. |
| `there is no file or folder "…", and no collection of that name in the app` | Check the name, capital letters too. |
| `there is no file "…", and no environment of that name` | Check the name after `--env`, capital letters too. |
| `a folder inside a folder is not read; is this one collection?` | You gave the folder that holds all your collections. Give one of those inside it. |
| `could not read the whole collection: …` | The file that it names is broken, such as by a merge conflict. |
| `Variable has no value: {{…}}` | Set it with `--env`, `--var` or `--var-env`. If a login sets it, check that the login runs first. |
| `the Secret value of … cannot be decrypted on this computer` | It was encrypted on another computer. Give it with `--var-env`. |
| `the environment variable is not set, or is empty` | Set it in your shell or your CI server. On GitHub, pull requests from forks do not get secrets. |
| `Could not be tried: the address is not valid` | Check the request's URL, and the values of the variables in it. |
| `Could not be tried: a file to send is not there` | Put the file at the path that the request has, or choose it again in the app. |
| `could not open "…"` | Something is there that you may not read. Check its permissions. |
| `Request timed out` | Raise the limit with `--timeout`. |
| `Certificate not trusted` | For a test server with a certificate of its own, use `--insecure`. |

**It passes in the app but fails here?** Look at the variables first, as the app may use another environment. The command also uses the app's default settings, not yours. A file to upload must be at the same path as on the computer where you chose it.

Only run collections that you trust with your secrets: their scripts can change where a request is sent.
