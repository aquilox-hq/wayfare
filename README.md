<p align="center"><img src="docs/banner.png" alt="Wayfare: send, test and load-test your APIs in one place" width="100%"></p>

# Wayfare

A desktop API client for macOS, Windows and Linux, built with Go and [Wails v3](https://v3.wails.io/).

## What it does

- Send HTTP requests, including `QUERY`, with JSON, text, form, file and binary bodies.
- Sign in with a bearer token, Basic auth, an API key or OAuth 2.0 client credentials, set on a request or taken from its folder or collection.
- See status, size, a timing breakdown, headers, cookies and the body.
- Save requests in collections and folders, one YAML file each. Changes made outside the app, such as by `git pull`, show when you return to its window.
- Fill `{{variables}}` from environments, with secret values hidden on screen and left out of exports. Mark one as protected, such as production, and the Send button turns red and names it while it is in use.
- Write scripts that run before a request and test its response (`wa.*`, with `pm.*` so Postman's work too).
- Run a folder or a whole collection in order as a **Normal test**: variables carry from one request to the next, with a live log, a results page, and Test history that keeps the last 50 runs and exports a run as JSON or JUnit.
- Run a saved collection in a pipeline with the command `wayfare-cli`, whose exit code says whether its tests passed (see [Run in CI](#run-in-ci)).
- Look back at what you sent, and see each send as it went on the wire in the console.
- Paste a cURL command, or copy a request as one.
- Import Postman, OpenAPI 3, Bruno and Wayfare collections, and export to Postman or Wayfare, with environments.
- Do most things from the keyboard, with a command palette (⌘K or Ctrl K), in a dark or a light theme, each in Wayfare's colours, PyCharm's, Apple Music's or Spotify's.

Load testing and MCP support are planned, not built yet.

## Install

Download the build for your system from the repository's Releases page. These are beta builds: your files are kept from one version to the next. They are **not signed**, so your system will warn you.

| System | Download | To install |
|---|---|---|
| macOS 12 or later, Apple silicon (M1 or later) | `…-macos-arm64.zip` | Unzip and move `wayfare.app` to Applications. Open it once, then allow it under System Settings → Privacy & Security → Open Anyway. |
| Windows 10 or 11 | `…-windows-x64.zip` | Unzip and run `wayfare.exe`. If SmartScreen appears, choose More info → Run anyway. Needs the WebView2 runtime, which Windows 11 includes. |
| Ubuntu 24.04+ or Debian 13+ | `…-linux-amd64.deb` | `sudo apt install ./wayfare-…-linux-amd64.deb` |
| Fedora | `…-linux-x86_64.rpm` | `sudo dnf install ./wayfare-…-linux-x86_64.rpm` |
| Other 64-bit Linux | `…-linux-x86_64.AppImage` | `chmod +x` the file, then run it. |

## Run in CI

`wayfare-cli` runs a saved collection without the app, and exits with an error when a test fails. It is a download of its own on the Releases page, a single file that needs nothing installed: `wayfare-cli-…` for Linux (`amd64`, `arm64`), macOS (`arm64`) and Windows (`x64`).

Keep the collection's folder in your repository (see [Your data](#your-data) for where the app has it), then:

```sh
wayfare-cli run --var baseUrl=https://staging.example.com --var-env token=API_TOKEN --junit report.xml ./api-tests
```

- `--folder <name>` runs one folder of the collection. Requests run in the order of their names, those outside folders first, so name one that must come first "01 Log in".
- `--env-file <file>` takes variables from an environment's YAML file, and `--var name=value` sets one. For a secret, use `--var-env name=VAR`: it reads the shell's variable `VAR`, so that the secret is not in the command.
- `--junit <file>` and `--json <file>` write a report.
- `wayfare-cli help` lists the rest: iterations, a delay, stopping at the first failure, the time limit and TLS checks.

It exits with 0 when every request passed, 1 when a request could not be sent or a script or test failed, and 2 when the run could not start or finish. A 4xx or 5xx status alone is not a failure, so add a test for the status you expect.

In GitHub Actions, with the version you downloaded:

```yaml
- uses: actions/checkout@v7
- name: Install wayfare-cli
  env:
    VERSION: v1.0.0 # a release that has wayfare-cli
  run: |
    curl --fail --location "https://github.com/aquilox-hq/wayfare/releases/download/$VERSION/wayfare-cli-$VERSION-linux-amd64.tar.gz" | tar -xz -C "$RUNNER_TEMP" wayfare-cli
- name: Test the API
  env:
    API_TOKEN: ${{ secrets.API_TOKEN }}
  run: |
    "$RUNNER_TEMP/wayfare-cli" run --var baseUrl=https://staging.example.com --var-env token=API_TOKEN --junit report.xml ./api-tests
```

What it prints holds no address, header, body or variable's value, but a failed test's message may quote the response, and so may a report. A script can send your secrets elsewhere, by changing a variable such as `baseUrl`: run only collections you trust with them. A request that uploads a file needs it at the same path as on the computer where it was chosen.

## Your data

Everything stays on your computer, in a `wayfare` folder:

- macOS: `~/Library/Application Support/wayfare`
- Windows: `%AppData%\wayfare`
- Linux: `~/.config/wayfare`

**Environment values are stored as plain text**, API keys included. Typed bearer tokens, Basic passwords, API key values and OAuth 2.0 client secrets are not written to saved requests; `{{variables}}` are. A folder or collection can set the sign-in its requests inherit. History leaves them out too, with headers such as `Authorization`, but keeps URLs and request bodies as you typed them.

## Develop

Needs Go, Node and the Wails CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`). On Linux, also `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

```sh
wails3 dev      # run with live reload
wails3 build    # binary in bin/
wails3 package  # installable app for the current OS
go test ./...   # Go tests (after a first build, which makes the frontend they embed)
```

To change the version, run `.github/scripts/version.sh set <version>`: it writes `build/config.yml` and, in each system's form, the packaging files under `build/`. Pushing a tag of that version, such as `v1.0.0`, builds all three systems and `wayfare-cli`, and drafts a release; a version with a suffix, such as `v1.1.0-beta.1`, drafts a pre-release.

## Layout

- `main.go`: embeds the built frontend and starts the app
- `cmd/wayfare-cli/`, `internal/cli/`: the command that runs a collection without the app
- `internal/app/`: the app and its window; it makes the services and registers them
- `internal/services/`: the services the interface calls, a package for each
- `internal/core/`: the logic, plain Go with no Wails, for sending requests, running scripts and runs
- `internal/store/`: what is kept on disk: saved requests, environments, history and runs
- `internal/formats/`: other tools' formats: cURL, Postman, OpenAPI, Bruno and Wayfare's own
- `frontend/src/`: SolidJS interface styled with Tailwind
- `frontend/src/design-system/`: tokens, Tailwind theme and components, documented in `DESIGN.md`
- `build/`: per-OS packaging

Project conventions are in `AGENTS.md`.

## License

[GNU General Public License v3.0](LICENSE) or any later version (`GPL-3.0-or-later`).
