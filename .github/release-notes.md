The second beta of Wayfare, a desktop API client for macOS, Windows and Linux.

Your files from beta.1 and the alphas open as they are. It still has rough edges; please report them (see the end).

## New since beta.1

- **Big responses:** large bodies open without loading all at once, up to 32 MB on screen, and Save body writes the whole of one to a file.
- **Find and filter:** search a response body (⌘F or Ctrl F), and filter JSON with a JSONPath.
- **Pictures, PDFs and binary data:** pictures and PDFs are drawn in Preview, and other binary bodies open in hex.
- **HTML Preview:** when a page has pictures on other servers, Show images loads them for that page.
- **Variables:** suggestions as you type `{{`, and variables coloured in every field. The token can be shown and hidden.
- **Scripts** can read a whole response body, up to 10 MB.
- **Long runs:** the run's pages stay quick, and fit small windows. **A run now sends at most 5,000 requests**, iterations included.
- **Settings:** the theme is picked from preview cards.
- **Look:** a smaller right-click menu and a thinner bar over the response body.

## What's in it

- **Requests:** all the usual methods and `QUERY`, with JSON, text, form-data, URL-encoded and binary bodies.
- **Responses:** status, size, a timing breakdown, headers, cookies, and the body formatted, searched or saved.
- **Collections:** saved requests and folders, one YAML file each, with Postman import and export.
- **Environments:** `{{variables}}` filled in as you send, with import and export in three formats.
- **Scripts and tests:** run before a send and on its response, with the results on the Tests tab.
- **Runner:** run a folder or a whole collection in order, with a live log, the last 50 runs kept, and JSON or JUnit reports.
- **History:** what you sent, for each collection, ready to open again.
- **cURL:** paste a command into the URL bar, or copy any request as one.
- **Keyboard:** a command palette (⌘K or Ctrl K) that runs commands and finds requests and tabs, and ⌘/Ctrl T, W, S and Enter.
- **Settings:** theme, redirects, retries, timeout, TLS verification and cookies.

## Downloads

| System | File |
|---|---|
| macOS 12 or later, Apple silicon (M1 or later) | `…-macos-arm64.zip` |
| Windows 10 or 11, 64-bit | `…-windows-x64.zip` |
| Ubuntu 24.04+ or Debian 13+ | `…-linux-amd64.deb` |
| Fedora | `…-linux-x86_64.rpm` |
| Other 64-bit Linux | `…-linux-x86_64.AppImage` |

These builds are **not signed**, so your system will warn you the first time. The [README](../../blob/main/README.md#install) says how to open them.

## Before you use it

- While a response is on screen, its whole body is kept in a temporary file that only you can open. It is removed when the response is closed or the app quits.
- History leaves out typed tokens, passwords in URLs and values with secret names, but keeps the rest of a URL, and JSON and text bodies, as you typed them.
- **Environment values are stored as plain text**, API keys included. A secret variable is left out of an export, but every other value is in it.
- PDF Preview has not been checked on Windows or Linux. If it shows nothing, use Save body, and tell us.
- A script an imported collection brings can change an environment, such as a base URL. Read it first; the Tests tab lists what it changed.
- Scripts that use `wa.*` do not run in Postman.
- An AppImage run on its own is not added to your applications, so Linux shows its ID (`com.wayfare.app`) and a generic icon. Use the `.deb` or `.rpm` to avoid that.
- There is no automatic update yet: watch the repository's releases for the next beta.

## Report a problem

Open a [bug report](../../issues/new?template=bug.yml). It asks for your Wayfare version (Settings → About) and your system.
