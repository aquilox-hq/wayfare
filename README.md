<p align="center"><img src="docs/banner.png" alt="Wayfare: send, test and load-test your APIs in one place" width="100%"></p>

# Wayfare

A desktop API client for macOS, Windows and Linux, built with Go and [Wails v3](https://v3.wails.io/). See the [website](https://wayfare.aquilox.com) and the [wiki](https://wayfare.aquilox.com/wiki/), which has a guide for each part of the app.

<p align="center"><img src="docs/benchmark.png" alt="Wayfare shows its content 0.8 s after launch, Bruno 2.5 s and Postman 3.3 s. 20 seconds after launch, Wayfare uses 150 MB of memory, Bruno 465 MB and Postman 770 MB." width="100%"></p>

These are repeat launches on one Mac. The [launch benchmark](benchmarks/launch/README.md) says how they were measured, what they do not show, and how to run them yourself.

## What it does

- Send HTTP requests, including `HEAD`, `OPTIONS` and `QUERY`, with JSON, text, form, file and binary bodies.
- Sign in with a bearer token, Basic auth, an API key or OAuth 2.0 client credentials, set on a request or taken from its folder or collection.
- See status, size, a timing breakdown, headers, cookies and the body.
- Save requests in collections and folders, one YAML file each. Changes made outside the app, such as by `git pull`, show when you return to its window.
- Fill `{{variables}}` from environments, with secret values hidden on screen and left out of exports. Mark one as protected, such as production, and the Send button turns red and names it while it is in use.
- Write scripts that run before a request and test its response (`wa.*`, with `pm.*` so Postman's work too). [Write scripts](https://wayfare.aquilox.com/wiki/scripts/) teaches them by example.
- Run a folder or a whole collection in order as a **Normal test**: variables carry from one request to the next, with a live log, a results page, and Test history that keeps the last 50 runs, opens the results of each, and exports a run as JSON or JUnit.
- Run a saved collection in a pipeline with the command `wayfare-cli`, whose exit code says whether its tests passed (see [Run in CI](#run-in-ci)).
- Look back at what you sent, and see each send as it went on the wire in the console.
- Paste a cURL command, or copy a request as one.
- Import Postman, OpenAPI 3, Bruno and Wayfare collections, and export to Postman or Wayfare, with environments.
- Do most things from the keyboard, with a command palette (⌘K or Ctrl K), in a dark or a light theme, each in Wayfare's colours or in a [theme](https://wayfare.aquilox.com/wiki/themes/) that you install (PyCharm, Apple Music and Spotify are in the list) or make.
- Let an AI agent build, send and test requests in Wayfare through an MCP server, which you enable in Settings → Extensions and turn on in its own dialog. [Let an AI agent use Wayfare](https://wayfare.aquilox.com/wiki/mcp/) is the guide, and [Agent safety](https://wayfare.aquilox.com/wiki/agent-safety/) says what an agent can and cannot do.
- Open again with the saved requests you had open in tabs.
- Update itself: the status bar says when there is a new version, and Settings → About shows what is new in it, downloads it when you ask and restarts into it (on macOS, Windows and with the AppImage). Settings → About has the choice between stable versions and betas.

Load testing is planned, not built yet.

## Install

Download the build for your system from the repository's Releases page. Your files are kept from one version to the next. The builds are **not signed**, so your system will warn you. The [install guide](https://wayfare.aquilox.com/wiki/install/) shows each step.

| System | Download | To install |
|---|---|---|
| macOS 12 or later, Apple silicon (M1 or later) | `…-macos-arm64.zip` | Unzip and move `wayfare.app` to Applications. Open it once, then allow it under System Settings → Privacy & Security → Open Anyway. |
| Windows 10 or 11 | `…-windows-x64.zip` | Unzip and run `wayfare.exe`. If SmartScreen appears, choose More info → Run anyway. Needs the WebView2 runtime, which Windows 11 includes. |
| Ubuntu 24.04+ or Debian 13+ | `…-linux-amd64.deb` | `sudo apt install ./wayfare-…-linux-amd64.deb` |
| Fedora | `…-linux-x86_64.rpm` | `sudo dnf install ./wayfare-…-linux-x86_64.rpm` |
| Other 64-bit Linux | `…-linux-x86_64.AppImage` | `chmod +x` the file, then run it. |

## Run in CI

`wayfare-cli` runs a saved collection without the app, and exits with an error when a test fails. Install it from the app, in Settings → Extensions, or for a pipeline download it from the Releases page: one file for Linux, macOS or Windows that needs nothing else installed.

```sh
wayfare-cli run --var baseUrl=https://staging.example.com --var-env token=API_TOKEN -o report.xml ./api-tests
```

[Run collections from the command line](https://wayfare.aquilox.com/wiki/cli/) is the guide: the first run, variables and secrets, reports, GitHub Actions and GitLab, and every flag.

## Your data

Your work stays on your computer, in a `wayfare` folder. The [privacy policy](https://wayfare.aquilox.com/wiki/privacy/) says what Wayfare keeps, and what it sends to whom.

The folder is:

- macOS: `~/Library/Application Support/wayfare`
- Windows: `%AppData%\wayfare`
- Linux: `~/.config/wayfare`, or `~/.var/app/com.aquilox.wayfare/config/wayfare` for the Flatpak

The Flatpak does not see the files of a `.deb`, `.rpm` or AppImage. To bring them along, close the app and copy the first Linux folder to the second.

**Mark a variable as Secret to have its value encrypted on disk.** Other environment values are stored as plain text. The key is `secrets.key` in the same folder: back it up with your environments, as Secret values cannot be read without it, and do not share it. Encryption protects an environment file that is shared or copied alone, not from someone who can read the whole folder.

**A saved request's file never holds a typed bearer token, Basic password, API key value or OAuth 2.0 client secret.** Saving the request keeps it encrypted in `request-secrets.json`, in the same folder and with the same key, so whoever you share the request with does not get it. Use a `{{variable}}` for that. A folder or collection can set the sign-in its requests inherit. History leaves them out too, with headers such as `Authorization`, but keeps URLs and request bodies as you typed them.

## Develop

Needs Go, Node and the Wails CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`). On Linux, also `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

```sh
wails3 dev      # run with live reload
wails3 build    # binary in bin/
wails3 package  # installable app for the current OS
go test ./...   # Go tests (after a first build, which makes the frontend they embed)
```

To change the version, run `.github/scripts/version.sh set <version>`: it writes `build/config.yml` and, in each system's form, the packaging files under `build/`. This is done on a release branch, such as `release/1.2.0`, made from `main` and merged back into it after the release. Pushing a tag of that version, made on the branch, such as `v1.2.0`, builds all three systems and `wayfare-cli`, and drafts a release; a version with a suffix, such as `v1.1.0-beta.1`, drafts a pre-release.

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
- `benchmarks/launch/`: how fast the app opens and how much memory it uses, next to Bruno and Postman, with the raw results

Project conventions are in `AGENTS.md`.

## License

[GNU General Public License v3.0](LICENSE) or any later version (`GPL-3.0-or-later`).
