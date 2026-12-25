The second beta of Wayfare 1.0, a desktop API client for macOS, Windows and Linux.

Your files from the earlier betas and alphas open as they are. It still has rough edges; please report them (see the end).

## New since 1.0.0-beta.1

- **Command line:** `wayfare-cli` runs a saved collection without the app, in a terminal or a CI pipeline. It is not part of the app: install it in Settings → Extensions, which downloads it from here, or download it yourself.
- **Files that change outside the app:** after a `git pull`, the sidebar and your open tabs show the new content as you come back to Wayfare. Unsaved changes are kept, and Save warns you before it replaces a file that changed.
- **Search:** the top bar's search finds saved requests, open tabs and commands, best match first.
- **Protected environments:** mark one to be careful with, such as production. While it is in use, Send is red and names it.
- **Sign-in:** a new request starts with No auth. Choose Inherit from parent to take the sign-in of its folder or collection.
- **Reports:** a run's report says why a Before script failed.

## What's in it

- **Requests:** all the usual methods and `QUERY`, with JSON, text, form-data, URL-encoded and binary bodies, signed in with a bearer token, Basic auth, an API key or OAuth 2.0.
- **Responses:** status, size, a timing breakdown, headers, cookies, and the body formatted, searched, filtered or saved; pictures and PDFs drawn, and other binary data in hex.
- **Collections:** saved requests and folders, one YAML file each. Import from Postman, OpenAPI, Bruno or Wayfare, and export to Postman or Wayfare.
- **Environments:** `{{variables}}` filled in as you send, with import and export in three formats.
- **Scripts and tests:** run before a send and on its response, with the results on the Tests tab.
- **Runner:** run a folder or a whole collection in order, with a live log, the last 50 runs kept, and JSON or JUnit reports.
- **Command line:** `wayfare-cli` runs a collection in a terminal or a pipeline, with JUnit and JSON reports. The [guide](../../blob/main/docs/cli.md) shows how.
- **Console:** each send's request and response as sent, with the scripts' logs.
- **History:** what you sent, for each collection, ready to open again.
- **cURL:** paste a command into the URL bar, or copy any request as one.
- **Keyboard:** a command palette (⌘K or Ctrl K) that runs commands and finds requests and tabs, and ⌘/Ctrl T, W, S and Enter.
- **Settings:** theme and palette, timing chart, redirects, retries, timeout, TLS verification and cookies.

## Downloads

| System | File |
|---|---|
| macOS 12 or later, Apple silicon (M1 or later) | `…-macos-arm64.zip` |
| Windows 10 or 11, 64-bit | `…-windows-x64.zip` |
| Ubuntu 24.04+ or Debian 13+ | `…-linux-amd64.deb` |
| Fedora | `…-linux-x86_64.rpm` |
| Other 64-bit Linux | `…-linux-x86_64.AppImage` |
| `wayfare-cli`, for Linux, macOS and Windows | `wayfare-cli-…` |

These builds are **not signed**, so your system will warn you the first time. The [README](../../blob/main/README.md#install) says how to open them.

## Before you use it

- While a response is on screen, its whole body is kept in a temporary file that only you can open. It is removed when the response is closed or the app quits.
- History leaves out typed tokens, passwords in URLs and values with secret names, but keeps the rest of a URL, and JSON and text bodies, as you typed them.
- **Environment values are stored as plain text**, API keys included. A secret variable is left out of an export, but every other value is in it.
- A typed token, password or key is never saved in a request's file; use a `{{variable}}` to keep one. An OAuth 2.0 token is kept in memory only.
- The console shows what was sent, tokens and cookies included. It is never written to disk.
- Installing `wayfare-cli` is tested on Windows and Linux, but its page in Settings → Extensions has not been tried by hand there. If something looks wrong, tell us.
- PDF Preview has not been checked on Windows or Linux. If it shows nothing, use Save body, and tell us.
- A script an imported collection brings can change an environment, such as a base URL. Read it first; the Tests tab lists what it changed.
- Scripts that use `wa.*` do not run in Postman.
- An AppImage run on its own is not added to your applications, so Linux shows its ID (`com.wayfare.app`) and a generic icon. Use the `.deb` or `.rpm` to avoid that.
- If you install `wayfare-cli` from Settings → Extensions, it goes in a folder of yours: `~/.local/bin`, or `%LocalAppData%\Programs\wayfare-cli` on Windows. Deleting the app does not delete it, so press Uninstall in Settings → Extensions first.
- There is no automatic update yet: watch the repository's releases for the next beta.

## Report a problem

Open a [bug report](../../issues/new?template=bug.yml). It asks for your Wayfare version (Settings → About) and your system.
