# Open past runs, and send HEAD and OPTIONS

Wayfare 1.2.0, a desktop API client for macOS, Windows and Linux.

Your files from earlier versions open as they are. If something does not work, please report it (see the end).

**To update:** if you have 1.1.1, 1.1.0 or one of its betas, Wayfare offers you this version by itself, on macOS, Windows and with the AppImage. From 1.0.0 or an earlier beta, install it by hand, as those versions cannot update themselves.

## New since 1.1.1

- **Open a past run.** Click a run in Test history to see its results again: each request, its status and time, and why a test failed. You can run it again from there, as long as its requests are still saved. Responses are not kept with a run.
- **HEAD and OPTIONS requests.** Both are in the method list beside the URL, and OPTIONS has its own colour.
- **Close tabs from the list.** When your tabs do not all fit, each one in the list of open tabs has a close button.
- **Better with cURL.** You can paste a `curl` command that sends a HEAD (`curl -I`) or OPTIONS request. A HEAD request is copied with `--head`, so that `curl` no longer waits for a body that never comes.
- **Small fixes.** A long method, such as OPTIONS, no longer runs into the request's name in the sidebar. More themes is now beside the Theme title in Settings → Appearance, and links to the guides open Wayfare's website.

## New in 1.1.1

- **What's new, inside the app.** When there is a new version, Settings → About shows its title, and What's new lists what changed, before you download anything.
- **A new version is easier to notice.** The status bar says Update Available in the accent colour, and opens Settings → About. Before, it started the download at once.
- **A clearer About page.** Updates and links have their own parts, and the update channel, Stable or Beta, is a dropdown.

## New in 1.1.0

- **AI agents can use Wayfare.** Turn on its MCP server, and an agent such as Claude Code, Codex or Gemini CLI can build requests, send them, run collections and fix what fails. It is off until you enable it in Settings → Extensions. Agents send only to the servers you allow, are not shown the secrets that Wayfare knows, and you can undo what they change. Read the [guide](https://wayfare.aquilox.com/wiki/mcp/), and [what agents can and cannot do](https://wayfare.aquilox.com/wiki/agent-safety/).
- **Updates from inside the app.** When there is a new version, Wayfare downloads it when you ask, and restarts into it. Only files signed by Wayfare are installed. Settings → About has the choice between stable versions and betas.
- **Secrets are encrypted on disk.** This covers the environment values that you mark as Secret, and the tokens, passwords and keys typed in saved requests, which are now kept when you save.
- **Themes to install.** Settings → Extensions lists themes and tools, and a theme can come from a file too. The [guide](https://wayfare.aquilox.com/wiki/themes/) shows how to make one. PyCharm, Apple Music and Spotify are now themes to install: if you used one, you see Wayfare's colours until you install it.
- **Your tabs come back.** The saved requests you had open open again at the next start. Quitting asks first if you would lose unsaved work or stop a run.
- **Many tabs:** when they do not all fit, a button says how many are open, and lists them with a filter.
- **Who last modified a request**, and when, is shown after its name. The console says who sent each request: you or an agent.
- **Easier to read:** the parts of a URL have their own colours, and you can search the shortcuts in Settings.
- **Test history** opens from the History tab too, and shows a stopped run as neither passed nor failed.
- **One window:** opening Wayfare again shows the window that is already open.
- **Guides:** [writing scripts](https://wayfare.aquilox.com/wiki/scripts/), by example, and a [privacy policy](https://wayfare.aquilox.com/wiki/privacy/) that says what Wayfare keeps and sends.

## What's in it

- **Requests:** all the usual methods, with `HEAD`, `OPTIONS` and `QUERY`, with JSON, text, form-data, URL-encoded and binary bodies, signed in with a bearer token, Basic auth, an API key or OAuth 2.0.
- **Responses:** status, size, a timing breakdown, headers, cookies, and the body formatted, searched, filtered or saved; pictures and PDFs drawn, and other binary data in hex.
- **Collections:** saved requests and folders, one YAML file each. Import from Postman, OpenAPI, Bruno or Wayfare, and export to Postman or Wayfare.
- **Environments:** `{{variables}}` filled in as you send, with import and export in three formats.
- **Scripts and tests:** run before a send and on its response, with the results on the Tests tab.
- **Runner:** run a folder or a whole collection in order, with a live log, the last 50 runs kept, and JSON or JUnit reports.
- **Command line:** `wayfare-cli` runs a collection in a terminal or a pipeline, with JUnit and JSON reports. The [guide](https://wayfare.aquilox.com/wiki/cli/) shows how.
- **Console:** each send's request and response as sent, with the scripts' logs.
- **History:** what you sent, for each collection, ready to open again.
- **cURL:** paste a command into the URL bar, or copy any request as one.
- **AI agents:** an MCP server, off by default, with which an agent can use Wayfare within limits that you set.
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

These builds are **not signed**, so your system will warn you the first time. The [install guide](https://wayfare.aquilox.com/wiki/install/) says how to open them.

## Before you use it

- **Going back to an older version:** once 1.1.0 or later has opened your environments, any version before 1.1.0, its betas included, cannot read those that hold a Secret value. Copy your `wayfare` folder first if you may want to go back.
- What an agent reads can go to the company that runs it. Use test accounts, and mark production environments as Protected.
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
