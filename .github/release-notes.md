A beta of Wayfare 1.1, a desktop API client for macOS, Windows and Linux.

Your files from the earlier betas open as they are. If something does not work, please report it (see the end).

## New since 1.1.0-beta.1

If you have 1.1.0-beta.1, install this one by hand: that version is offered only full releases.

- **Beta updates:** Settings → About now lets you choose an update channel. Stable, the default, offers full releases only. Choose Beta to be offered the next betas too. Leaving Beta never installs an older version.
- **Themes to install:** Settings → Extensions lists themes and tools. Search or filter the list, then open one to install, update or uninstall it. An installed theme also appears in Settings → Appearance.
- **Your own themes:** install a theme from a file. The [guide](../../blob/main/docs/themes.md) shows how to make one.
- **PyCharm, Apple Music and Spotify are now themes to install.** Only Wayfare Dark and Wayfare Light come with the app. If you used one of the others, you see Wayfare's colours until you install it from Settings → Extensions.
- **A file in the command line tool's place:** if you already have your own `wayfare-cli` there, Settings → Extensions offers to replace it, which keeps yours under another name, or to delete it. Both ask first.
- **About** has a simpler layout. Copy details is gone; select the version and platform to copy them.

Coming from 1.0.0-beta.3 or earlier? See also [what was new in 1.1.0-beta.1](../../releases/tag/v1.1.0-beta.1).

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
- **Settings:** dark and light themes, with more to install, timing chart, redirects, retries, timeout, TLS verification and cookies.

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
- **Mark keys and tokens as Secret.** Environment values that you mark as Secret are encrypted on disk and left out of an export. The others are stored as plain text, and an export holds them.
- A typed token, password or key is never written in a request's file. Saving the request keeps it encrypted in a separate file on your computer, so someone you share the request with does not get it. To share a request that signs in, use a `{{variable}}`. An OAuth 2.0 token is kept in memory only.
- The console shows what was sent, tokens and cookies included. It is never written to disk.
- Installing `wayfare-cli` is tested on Windows and Linux, but its page in Settings → Extensions has not been tried by hand there. If something looks wrong, tell us.
- PDF Preview has not been checked on Windows or Linux. If it shows nothing, use Save body, and tell us.
- A script an imported collection brings can change an environment, such as a base URL. Read it first; the Tests tab lists what it changed.
- Scripts that use `wa.*` do not run in Postman.
- An AppImage run on its own is not added to your applications, so Linux shows its ID (`com.aquilox.wayfare`) and a generic icon. Use the `.deb` or `.rpm` to avoid that.
- If you install `wayfare-cli` from Settings → Extensions, it goes in a folder of yours: `~/.local/bin`, or `%LocalAppData%\Programs\wayfare-cli` on Windows. Deleting the app does not delete it, so press Uninstall in Settings → Extensions first.
- Wayfare looks for a new version on GitHub as it starts and once a day. You can turn this off in Settings → About. It also reads the list of extensions from GitHub when you open Settings → Extensions. The `.deb` and `.rpm` say when there is one, but you install it yourself.

## Report a problem

Open a [bug report](../../issues/new?template=bug.yml). It asks for your Wayfare version (Settings → About) and your system.
