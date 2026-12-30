# AGENTS

You are an expert Go + Wails engineer building Wayfare, a desktop API client.

Write clean, simple, maintainable code: clarity over abstraction, plain code over clever code, small working pieces.

People review and maintain this code, so:

- **Simple over short.** A few plain lines are better than one clever line.
- **Reuse before repeating (DRY).** Before writing something, look for what already does it (a helper in `lib/`, a design-system component, a Go function) and use it. When the same logic is needed a second time, move it to one place that both call, rather than copying it. This is about the same logic, not code that only looks alike: two things that change for different reasons stay apart.
- **No shortcuts.** Never make a problem go away with a special case, a skipped check or a silenced error. Find the cause, weigh the ways to fix it, and choose the one that fits the design.
- **Comment the hard parts.** Where logic is not obvious from reading it, add a comment that says why it works this way.

## The docs

Read the ones a task touches before starting. Where they disagree, this file wins.

| File | What it holds | When to read it |
|---|---|---|
| `AGENTS.md` | the rules, and the facts about the app | always |
| `docs/architect-skills.md` | planning a feature across Go and the frontend, and finishing it | before a new feature |
| `docs/go-skills.md` | how to write the Go side | before Go work |
| `docs/frontend-skills.md` | how to write the frontend | before frontend work |
| `DESIGN.md` | the design system: tokens, components, layout sizes | before UI work (the parts the screen touches) |
| `docs/cli.md` | the user's guide to `wayfare-cli`, kept short: how to use it, never how it works inside, which is in `docs/architecture/` | before changing the command |
| `docs/themes.md` | the guide for people who use or make a theme: the file, its colours, adding one to the catalogue | before changing the theme format or `extensions/` |
| `docs/mcp.md` | the guide for people who use an AI agent with the app: turning the server on, setting up an agent, giving it a job | before changing the MCP server's dialog or its tools |
| `docs/agent-safety.md` | what AI agents can and cannot do in the app, for its users | before changing a tool of `internal/services/agents` or a rule of `internal/core/agentrules` |
| `docs/scripts.md` | the guide for people who write scripts, by example; every example is run by `internal/core/script/guide_test.go` | before changing what a script can use |
| `docs/privacy.md` | the privacy policy: what the app keeps, what it sends and to whom | before the app contacts a new server, sends something more, or keeps something new |
| `docs/architecture/` | a short book on how the parts connect, following a request from the Send button to the server and back | when new to the project |

Roadmap: https://claude.ai/artifact/26P2cErfQH5LNCp7ZsVQkr

## Project overview

Wayfare is a desktop API client for **macOS, Windows and Linux only**. There is no mobile, web or server build; do not add one. On macOS it is built for Apple silicon alone, not as a universal app, which would double the download for Intel Macs that are no longer sold.

Its screens follow the sample design: a collections sidebar, request tabs, a URL bar with `{{variables}}`, a request editor (Params, Headers, Body, Auth, Scripts, Settings), a response pane (status, time, size, timing, body, headers, cookies, tests), History, Environments and the runner. Planned: Load tests, testing MCP servers.

## How to work

1. Understand the request. If it is unclear, ask. If there is a better approach, suggest it.
2. Plan it with `docs/architect-skills.md`, then read the skills doc for each side it touches.
3. Justify each change to the user before you make it: what it changes, the rule in these docs or the problem in the app that asks for it, and what it costs (a visible change, a renamed binding, a moved file). Leave out a change you cannot justify. This lets the user drop a change before the work is done, not after.
4. Build the smallest useful version end to end, following the existing patterns. Keep the change focused: do not rewrite unrelated code.
5. Keep it simple. Refactor only when repetition or complexity appears.
6. Fix every error, run the commands under "Validation", and for a UI change look at the result.
7. Report briefly: what changed, how to test it, and only what was actually checked.

Suggest only what solves a real problem in this app. A general rule that buys nothing here is left out, not proposed.

### Ask first

Ask the user, and wait for a yes, before:

- **Adding a library**, in Go or npm. Say what it saves, for example: "This could be done by hand, but TanStack Virtual would keep long lists fast. Do you want me to add it?" Prefer the Go standard library and Wails' own runtime.
- **Changing the format of a file that holds the user's work**, or deleting the user's files.
- **Committing, or merging into `main`** (see "Git").

## Tech stack

- Go (version in `go.mod`)
- Wails v3 (`github.com/wailsapp/wails/v3`, version in `go.mod`)
- Frontend: SolidJS 2 + TypeScript + Vite
- Tailwind CSS v4, themed by the design system's tokens
- Fonts bundled with `@fontsource/inter` and `@fontsource/jetbrains-mono`
- CodeMirror 6 for code editing (JSON, JavaScript, markup), used only through the design system's `CodeEditor`
- `go.yaml.in/yaml/v3` for the saved request files
- `golang.org/x/net/publicsuffix` for the cookie jars
- `github.com/modelcontextprotocol/go-sdk` for the MCP server, which speaks the protocol of 2026-07-28 and the older ones
- `github.com/godbus/dbus/v5`, which Wails brings, to see whether Linux has a session bus
- `golang.org/x/sys` for the user's PATH in the Windows registry
- `github.com/dop251/goja` for the scripts of a request (pure Go JavaScript, no cgo)
- npm (`frontend/package-lock.json`)
- Vitest for the frontend's tests: the pure helpers in `src/lib/`, `request/saved.ts`, `request/follow.ts`, `request/session.ts`, `request/keeping.ts`, `request/outgoing.ts` (its cases, `internal/store/storage/testdata/outgoing.json`, are shared with Go's `storage.Outgoing`, which works out what is sent, so the screen says the same), `response/bodyView.ts`, `runner/results.ts`, and the design system's tokens and `CodeEditor/lines.ts` and `escape.ts`, each with a `.test.ts` beside it
- Linters: golangci-lint for Go (`.golangci.yml`), Biome for the frontend (`frontend/biome.json`). Fix what they find; where a finding is wrong, suppress that one line with a comment that says why (`// biome-ignore lint/…: reason`), never a whole rule. Biome's formatter is off: keep the style of the file you are in (4 spaces, double quotes on imports, single quotes elsewhere).

`frontend/.npmrc` asks for releases at least 7 days old. npm ignores that setting, so check the publish date (`npm view <pkg> time`) before installing.

Do not add other major libraries (a component kit, a router, a state library) without a strong reason; see "Ask first".

## Wails v3 has changed — do not trust your training data

Most Wails examples online, and most of what you remember, are for v2. v3 renamed and moved much of the API (`application.New`, services instead of `Bind`, `app.Window.NewWithOptions`, `@wailsio/runtime`, Taskfile builds).

Before writing code that touches a Wails API:

1. Read the Wails version in `go.mod`.
2. Look it up in the v3 docs: https://v3.wails.io/ (or run `wails3 docs`).
3. When the docs are thin, read the source in the module cache: `$(go env GOMODCACHE)/github.com/wailsapp/wails/v3@<version>/pkg/application/`.

Never answer from memory.

## Commands

The Wails CLI and golangci-lint live in `~/go/bin`; it must be on `PATH`. Install golangci-lint at the version CI uses: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`.

```sh
wails3 dev                  # run with live reload (Go and frontend)
wails3 build                # production binary in bin/
wails3 package              # installable app for the current OS
wails3 generate bindings -ts -i  # regenerate frontend/bindings after changing a Go service
wails3 doctor               # check the toolchain
gofmt -w .                  # format Go
go vet ./...                # vet Go
golangci-lint run           # lint Go (.golangci.yml)
go test ./...               # Go tests
cd frontend && npx biome lint          # lint the frontend (biome.json)
cd frontend && npm test                # frontend tests (Vitest, src/**/*.test.ts)
cd frontend && npm install <package>   # frontend dependency (ask first)
```

`wails3 build` also regenerates bindings and builds the frontend. The bindings are committed.

## Architecture

```
main.go                     embeds the built frontend and calls internal/app (the only Go file in the root)
extensions/                 the catalogue: every extension that can be installed, a folder each (`theme/<id>/`, `tool/<id>/`), and `index.json`, generated from their manifests
cmd/wayfare-cli/            the command that runs a collection without the app; only calls internal/cli
internal/app/               app and window setup; makes the services and registers them
internal/cli/               the command's flags, its run and what it prints; plain Go, no Wails imports
internal/services/          the services the frontend calls, one package for each; plain Go with Wails only for events and dialogs
  files/                    the system's file pickers, which every service opens through, and reading and writing the files they chose
  session/                  the session service: keeps the open tabs for the next start, and holds the app open while quitting would lose something (`session:closing`)
  settings/                 the settings service, which loads and saves them through internal/store/settings
  requests/                 the request service: sends a request through `core/sending`, and keeps the variables its scripts set; curl commands, the Scripts tab's import from and export to a Postman collection, and each send reported to the console (`console:entry`)
  environments/             the environment service; the files an import brings are added through it
  collections/              the collection service: saved requests, folders and collections, their export (Wayfare, Postman) and import (Wayfare, Postman, OpenAPI, Bruno, and Postman environments)
  history/                  the history service
  bodies/                   the body service: draws a picture or PDF response from its kept file (the asset server's `/bodies/` route), reads, indents, filters and saves it, and lets go of a body no tab shows
  extensions/               the extension service: lists the catalogue, installs and removes `wayfare-cli`, and says how it is
  themes/                   the theme service: lists, installs and removes themes, from the catalogue or a file
  updates/                  the update service: looks for a new version of the app, downloads it and restarts into it, through Wails' updater, and pushes how far it is (`updates:status`)
  runs/                     the run service: runs a list of requests (a Normal test), pushes each step as an event, keeps and exports the runs
  agents/                   the agent service: the MCP server, its tools for AI agents, and the checks on each call (see "Agents"), pushing how it is (`mcp:status`) and what an agent changed (`mcp:changed`)
internal/core/              the logic, the middle of the app; plain Go, no Wails imports
  engine/                   sends HTTP requests, times them, and records each request as it went on the wire (`wire.go`: a hop for it and each redirect)
  cookies/                  the cookie jars, one for each collection, in memory only
  agentrules/               the rules that agents are kept to: which servers they may send to, secrets taken out of texts, and how many requests in an hour
  bodytools/                works on a response's body as a stream: says what kind it is (text, data, a picture or a PDF), lays it out in hex, indents JSON, cuts a page at a whole character, picks values by a JSONPath
  catalogue/                what an extension says of itself (its manifest) and the checks every type shares, which Wayfare it needs, and reading the catalogue from GitHub
  themes/                   reads and checks a theme's file, and knows the palettes that come with the app
  fetch/                    the HTTP client that downloads the app's own files: no time limit in all, but it gives up on a silent server
  updates/                  why this copy of the app cannot replace itself, if it cannot, the channels and the newest version in GitHub's list of releases, and the public key that a new version is checked with
  extensions/               the parts installed apart from the app: the files of its release and their fingerprints (`release.json`, empty but in a release), and downloading, checking and unpacking one
  sending/                  sends one request with its scripts, variables and cookies: the one way a request goes out, alone or in a run
  runner/                   sends a plan of requests in order (delay, iterations, pause, stop) and checks it before it starts
  script/                   runs a script (JavaScript, in goja): the `wa.*` API, with `pm.*` for Postman's; and keeps in memory the collection and global variables scripts set
internal/formats/           other tools' formats, read and written; plain Go, no Wails imports
  curl/                     curl commands
  wayfare/                  Wayfare's own collection file, with the environments, written and read
  imported/                 what the readers share: their notes, the rule that a file gives no typed secret, and folders put side by side
  openapi/                  OpenAPI 3 files, read as a collection and its environment
  bruno/                    Bruno collections as one OpenCollection YAML file, read with their environments
  postman/                  Postman collections (v2.1) and environments
  envtransfer/              environments written and read in Wayfare's and Postman's formats
internal/store/             what is kept on disk; plain Go, no Wails imports
  appfolders/               where the app keeps its files (settings, open tabs, collections, environments, typed secrets and the key of both, who modified the requests, history, runs, themes, the MCP server and what agents changed) under wayfare/ in the user's config folder
  settings/                 the settings (theme and the palette of each, animations, timing chart, redirects, retries, connection reuse, cookies, timeout, TLS verification, checking for updates and their channel, collection, environment), a JSON file in the user's config folder, with their defaults and checks
  diskfile/                 the app's folders, only the user's to read, files written whole (one per collection for history and runs), and file names made from the user's words
  session/                  which saved requests were open in tabs, a JSON file (`session.json`)
  agents/                   the setup of the MCP server (`mcp.json`, its keys encrypted), and what agents changed, with the files as they were (`agent-changes/`)
  modified/                 who last modified each saved request, the user or an agent, and when (`modified.json`)
  extensions/               the installed command line tool, the note of what the app wrote (`extensions.json`), and the user's PATH (the registry on Windows, a line in the shell's file elsewhere, which `shell.go` finds)
  themes/                   the installed themes, a folder each (`theme.json` and the icon)
  storage/                  saved requests, one YAML file each, and what each sends (`outgoing.go`)
  environment/              environments, one YAML file each, their Secret values encrypted
  secrets/                  encrypts and decrypts a value (AES-256-GCM) with the key in `wayfare/secrets.key`
  typedsecrets/             the tokens, passwords and keys typed in saved requests, encrypted in one file (`request-secrets.json`), and which request may have each back
  history/                  what has been sent, a JSON file for each collection
  bodies/                   the whole body of each response on screen, a file in a private temporary folder
  runs/                     the runs kept, summaries only, a JSON file for each collection, and their JSON and JUnit reports
build/                      per-OS packaging: darwin, windows, linux (generated by Wails; edit only config.yml, Info.plist, icons, the version in the Windows files, and for Linux `desktop`, `nfpm.yaml`, the desktop file task and `com.aquilox.wayfare.metainfo.xml`, the store listing that Flathub reads, and `com.aquilox.wayfare.png`, `appicon.png` at 512×512, the largest icon a Flatpak may have)
frontend/
  index.html                the root element
  bindings/                 generated from the Go services — never edit by hand
  src/
    index.tsx               renders the app
    App.tsx                 the screen's layout
    load.ts                 createLoad: data asked of Go for what is showing, newest answer only
    lib/                    pure helpers: url, rows, json, envJson, markup, pretty, format, tree, platform, errors, savedPath, progressGrid, variables, find, search, window, console, tests, system, updates, releaseNotes (what is new in a version, read from its notes), leaving, palettes, extensions, modified (who last modified a request, in words), mcp (what the screen says of the MCP server, and how each agent is set up) (no Solid imports), each tested in a .test.ts beside it; links, the app's website and its pages on GitHub; and method, the HTTP methods (`Method`), which the requests and the design system share
    design-system/          the design system; index.ts is its only entry point
      escape.ts             onEscape: Escape closes the newest open popup, wherever the focus is
      keepFocus.ts          createKeepingFocus: the focus kept when the button that had it goes, as when a page's buttons change places
      tokens/               tokens.json (the source), one CSS file per concern (spacing, radius, sizes, layers, motion, typography), and the status colour map
      theme/                a file of colours for each palette that comes with the app (dark.css, light.css), themeRule.ts (the same for an installed theme, as a style rule; tested), globals.css (Tailwind, its theme of the tokens, the base styles)
      primitives/           Text, Separator, Divided: the plain pieces the components are made of
      icons/                Icon (every icon) and Logo
      components/           one folder per component: Name.tsx, Name.types.ts (its props and variants), Name.styles.ts (its class maps), index.ts
    the folders below are one for each feature, holding its state and its components
    request/                the open requests and the request editor
      store.ts              open requests (the tabs) and the actions on them: opening, closing, sending
      saving.ts             writing tabs to their files, the questions before closing, tabs following moved and renamed files
      session.ts            which tabs open again at the start: the rules alone (tested)
      keeping.ts            which saved requests are open, written to disk as that changes, and opened again at the start (tested)
      follow.ts             what a tab does when its file is changed or deleted outside the app: the rules alone (tested)
      reloading.ts          the saved requests read again as the window gets the focus, and the tabs following their files
      editing.ts            changing what is in the active request: its fields, key/value tables and scripts
      outgoing.ts           what Go is given to send for a tab (its request with typed secrets, the settings), and what the screen says it sends
      saved.ts              between an open request and its file
      AuthPanel.tsx         the Auth tab; AuthFields.tsx is what it shares with the dialog of a folder or collection, and SecretField.tsx its field for a token, password or key
      inherit.ts            the sign-in a request takes from its folder or collection
      request.ts            an open request, and the choices it is made of
      cookies.ts            the stored cookies that go with the active request
      curl.ts               a pasted curl command opened as a request; a request copied as one
    response/               the response pane (its state is the request's); bodies.ts, what is read of each kept body (as sent, its indented copy, its hex), and letting go of those no tab shows; bodyView.ts, what the body pane shows (tested); bodyState.ts, the view, filter and text of one body, which BodyPanel draws in the pane and over the whole window
    collections/            collections.ts (the listing of saved requests); collectionFiles.ts (saved requests, folders and collections made, renamed, moved, deleted, imported and exported, with the tabs kept in step); the sidebar
    history/                history.ts (what has been sent from the collection showing), and its list in the sidebar, whose Test history opens the runner's `RunHistory`
    environments/           environments.ts (the environments, and the one in use), and the Environments dialog
    console/                console.ts (the sends the console holds, and whether its panel is open), ConsoleDrawer (where the panel sits, kept while closed, and its fade), the panel and its rows
    runner/                 runner.ts (the runner tabs: their setup, and the run going); results.ts (reading a run's results: what failed, why, where a variable came from, and a kept run as the results page reads one); keptRuns.ts (the runs kept on disk: cleared, and written as a report); the runner's pages
    settings/               settings.ts (the user's settings, loaded from and saved by Go), and the Settings dialog
    extensions/             the Extensions section of Settings: tool.ts (the command line tool: installing, updating and removing it, which goes on with the dialog closed), themes.ts (the installed themes and their stylesheet), themeActions.ts (installing, using and removing one), catalogue.ts (what can be installed), toolIcons.ts (the pictures of the tools: the command line tool's from `extensions/`, the MCP server's in `icons/`), and the list (`ExtensionsPanel`) with a page for each extension (`CommandLineToolPage`, `ThemePage`) or for installing from a file (`ThemeFilePage`)
    mcp/                    mcp.ts (how the MCP server is, as Go pushes it, and what an agent changed read again), changes.ts (what agents changed, read for its list and for Status), its page in Extensions (`McpPage`), its dialog (`McpDialog`: `StatusPanel`, `ConnectPanel`, `ServersPanel`, `ChangesPanel`), and the question before agents at work are cut off (`CutOffQuestion`)
    updates/                updates.ts (how an update is, as Go pushes it, and what can be done with it), its button in the status bar, how it is in About (`UpdateRow`, or `UpdateNews` once there is a new version), and what is new in it (`NotesDialog`)
    dialogs/                dialogs.ts (which request is being given a name; Settings, and the setting it opens at; notices, `failed`), and the request dialogs
    shell/                  the window's frame and what spans every feature:
      menus.ts              what each right-click menu offers
      commands.ts           what the command palette offers
      leaving.ts            quitting, and restarting into an update: the list of tabs is kept, and the user asked if something would be lost
      shortcuts.ts          every keyboard shortcut: the window-wide ones run from here, and Settings lists them all
      listPicker.ts         createListPicker: a list picked from while the focus stays in a field, as the command palette and TabPicker have
      tabStrip.ts           the order of the tab strip, where request and runner tabs mix
      *.tsx                 the top bar, the tab strip (RequestTabs, with TabPicker, the list of them when they do not fit, and TabParts, what both show of a tab), the status bar, the command palette and the window controls
DESIGN.md                   the design system: principles, tokens, component guidelines
docs/architecture/          how the parts connect, a chapter a file: the big picture, Go, the frontend, a send followed end to end, other journeys, adding something new, the command line tool
docs/architect-skills.md    how to plan a feature: done first, hard-to-reverse decisions, interface first, small steps, quality gates, review
docs/frontend-skills.md     how to build frontend features: workflow, components, state, a11y, security, checklist
docs/go-skills.md           how to build Go features: workflow, errors, concurrency, storage, security, tests, checklist
```

When a file grows past one clear job, split it by area (for example `history/HistoryList.tsx`, `lib/url.ts`), not by kind. A feature's state and its components share its folder.

### Go ↔ frontend

- Go does the work: HTTP requests, timing, file access, persistence. The frontend draws and handles input.
- **Requests to the APIs being tested are sent from Go, never with `fetch` from the webview.** The webview would apply CORS and could not report DNS, TCP and TLS timings.
- Expose Go to the frontend as a service: a struct registered with `application.NewService(...)` in `internal/app`. The frontend calls it through `frontend/bindings`.
- A method one service offers another is exported, so mark it `//wails:ignore` or the frontend gets a binding for it. A service's name carries into its binding (`CollectionService`), so keep it when moving a service.
- Go to frontend pushes (progress, file changes) use Wails events; register each with `application.RegisterEvent[T]` so its type reaches TypeScript.
- Packages under `internal/` depend in one direction: `core` imports none of the others; `store` imports only `core`; `formats` imports `core` and `store` (they read and write its requests and environments); `cli` and `services` may import all three; only `internal/app` imports `services`. Only `services` and `app` import Wails. `internal/layers_test.go` checks both.
- Keep logic that can be tested without a window (parsing, variable substitution, timing maths) in plain Go functions with tests.

### Saved requests

Each is a YAML file under `wayfare/collections/` in the user's config folder: `<collection>/<request>.yaml`, or `<collection>/<folder>/<request>.yaml`. There is always at least one collection, and the sidebar shows one at a time. The files have a `version`; change it, and add a migration, when the format changes. A request signs in with nothing, a bearer token, Basic auth, an API key (in a header or the query) or OAuth 2.0 client credentials, and its file holds only the chosen one. A typed token, password or key is never written in it: only one made of `{{names}}` alone (`storage.WithoutSecrets`, applied to every file written; the frontend has the same rule, `keptSecret`). Saving keeps a typed one apart (see "Typed secrets"). For OAuth 2.0, `engine.Sender` fetches the token as a request is sent and keeps it in memory, never on disk, until 30 seconds before it expires (one with no stated life is not kept, and a 401 drops it); the token request follows no redirect, and its time is not in the timing. An API key, like `Authorization`, is not carried to another domain on a redirect. A new request has no auth. One may also `inherit`: it then signs in as its folder says, or else its collection, kept in a hidden `.folder.yaml` in that directory (with a `version`, and with no typed secret at all: its dialog refuses one). The frontend resolves it (`request/inherit.ts`) as a tab is sent, so Go is given what is really used, and History records it. Go is given the request in the shape of its file, with its typed secrets (`toSend`; saving gives it `toSave`), and `storage.Outgoing` works out what goes on the wire. A request may hold two scripts, `pre` (before it is sent) and `tests` (on its response), run by `internal/core/script`. Scripts use `wa.*`; `pm.*` is there so that Postman's run too. A script can read the request and response and change variables, and nothing else (no network, no files), and stops after 5 seconds. It reads a response's whole body, from the file kept for the screen, only when it asks for it, and one over 10 MB (`script.MaxBody`) not at all: reading it fails the script with the size. A failing `pre` script stops the send. History does not keep scripts. Postman export and import carry the scripts of a request (`prerequest` and `test` events), not those of folders or the collection; one using `wa.*` will not run in Postman, and the export says so.

The files may change outside the app, as by a `git pull`, so they are listed again each time the window gets the focus (Wails' `common:WindowFocus`), and each open tab follows its file (`request/follow.ts`). A tab with nothing to lose takes a changed file, and closes when its file is deleted. One with unsaved changes keeps them: a line under the URL bar says that the file changed, with Load changes to take it, and after a deletion the tab stays as a request not saved. A tab with a saved secret that the changed file may not have (see "Typed secrets") waits for Load changes too, which drops it from the tab. Save looks at the file first: one that changed since the tab last read it is not written over until that line has been shown, so the first Save shows it and the next replaces the file. A file that cannot be read, such as one with a merge conflict, leaves its tab alone. Environments are not listed again, as they are not kept with the collections. A request deleted in the app goes the same way, as the list is read again after it.

Import and Export are dialogs, each with a format picked in a dropdown, never guessed from the file. Export writes Wayfare's own JSON (`internal/formats/wayfare`: the collection with every environment, Secret values left out, so the notice says the rest is in it) or a Postman Collection v2.1. Import reads Wayfare's, a Postman collection, a Postman environment (which Postman keeps apart), an OpenAPI 3 file or a Bruno collection (OpenCollection YAML, Bruno's Share, Single File), from a file picked in Go or one dropped on the dialog, which the webview reads and sends as text (the window takes no file drops itself, so only `DropZone` accepts one). An imported file is untrusted: the paths of files to upload are never taken from it, and a token, password or key only if it is made of `{{names}}`. Bruno's scripts use its own API, so they are left out. An OpenAPI 3 file (its own reader) becomes a request for each path and method, in folders by first tag, at `{{baseUrl}}`, with a new environment of the collection's name holding the server and the empty values its sign-ins name; nothing outside the file is read (`$ref` only within it), and examples are bounded. The environments an import brings are added under free names and never put to use: the notice names them. A pasted curl command gives what it signs in with, which is the user's own (`--user` becomes Basic auth), but never a file.

### Typed secrets

A token, password or key typed in a request is saved with it, but not in its file, as people put those files in Git: `internal/store/typedsecrets` keeps it in `wayfare/request-secrets.json` (with a `version`), encrypted with the key of the environments' Secret values (see "Environments and variables"), under the request's path. `CollectionService` does this alone: it is given a request with its secret, and gives one back with it, so that for the screen a typed secret is a field like any other, and one not saved yet is an unsaved change. The secret follows its request as it, its folder or its collection is renamed or moved in the app, and is forgotten when it is cleared or deleted there. One whose file is moved or deleted outside the app stays, as a file may come back with its Git branch. It is given back only while the request signs in the same way, to the same server and token URL, as a pulled address must not be given a secret typed for another. One that cannot be decrypted is kept, and the Auth tab says so, until a new one is typed. Exports, History and `wayfare-cli` never have it, and nor does a folder's or collection's sign-in, whose dialog takes only a `{{variable}}`.

### Who last modified a request

The breadcrumb over the URL bar ends with who last modified the request, and when: "Last modified" alone for the user, "Last modified by" and its name for an agent, or "Changed outside Wayfare". `CollectionService` notes it in `wayfare/modified.json` (with a `version`) at each save, rename, move and import, with the SHA-256 of the file. A file that no longer has it was changed outside, as by a `git pull`, and the time is then the file's own. It is not in the request's file, as Git merges lines without knowing who edited last, so a mark there would be wrong after a merge. A request that Wayfare has not saved since says nothing. A mark that cannot be written never stops a save: the listing says so in its problems.

### Open tabs and quitting

The saved requests that were open in tabs open again at the next start, after a crash too, as their files hold them. The screen writes their paths to `wayfare/session.json` (with a `version`) at most once a second while they change. What is not saved is never written there: a new request, or changes to a saved one, are gone when the app closes. Responses and runner tabs are not kept either. At the start (`request/session.ts`), a tab whose file is gone does not open; one whose file cannot be read, as with a merge conflict, does not open either, but stays in `session.json` for the next start. A session file that cannot be read is set aside as `session-unreadable.json` (or `-2`, if there is one), never written over: until that is done, `SessionService.Save` writes nothing. A write that fails is tried again at the next change, and as the app quits.

So quitting asks when something would be lost: unsaved work, a run in progress, a call of an agent, or the list of tabs if it could not be written. The screen tells Go so beforehand (`SessionService.Hold`), as Go must answer at once: while it is held, closing the window or quitting is refused, and `session:closing` has the screen say at once that it heard (`Heard`), write the tabs and ask. A screen that has not said so 5 seconds later is stuck, so the next try to quit goes through without asking. Nothing else holds the app, so a computer can shut down. Restarting into an update goes the same way (`shell/leaving.ts`). Closing a tab, or switching to another collection, asks too when unsaved work would be lost (`holdsWork`).

Only one copy of the app runs, as two would write over each other's files: a second one shows the window of the first and exits. `wails3 dev` counts as a copy too, so it does not start beside an installed Wayfare that is open. On Linux the copies find each other on the session's D-Bus; with none, each copy just runs (`canFindOtherCopy`).

What the user deletes (a request, folder, collection or environment) is deleted for good, after a question. A folder that holds files other than requests stays with them, and only its requests go. A collection's history and runs are cleared only once its requests are deleted.

### History

Every send is recorded in `wayfare/history/<collection>.json` (with a `version`), the newest 200, with variables unfilled. Nobody chose to keep these, so `internal/store/history` takes out typed tokens, a password in the URL, and the values of headers, query parameters and form fields whose names hold a secret word (`Authorization`, `Cookie`, `X-Api-Key`, `access_token`, `password`); `{{names}}` stay. Responses are not kept, only status and time.

### Runs

A runner tab (Run Folder, Run Collection) sends the checked requests in order, each as a normal send (scripts, variables, cookies, History). Go runs the loop (`internal/core/runner`) and pushes each step as `run:step`. A run sends at most 5,000 requests, iterations included (`runner.MaxSends`), as its pages hold a row for each. The log and the results table draw only the rows in view (`runner/rows.ts`). Variables carry from one request to the next; "Keep variable values" decides whether they are saved after it. Responses stay in memory only. Each run is kept in `wayfare/runs/<collection>.json` (with a `version`), the newest 50, as a summary: names, methods, paths, status, time, size and test results, never a URL, header or body. What stopped a step is said by `runner.Step.Failure`, the same in a kept run, a report and `wayfare-cli`'s output: a failure to send gives only its title, as its message may quote the address, but a variable with no value is named, and a request that could not be made gives the reason of `engine.Unsent`, which holds no address or path; a script's error and a failed test's message are kept, so a report can say why, though they may quote a response value. A click on a run in Test history opens it in a runner tab of its own (`openKeptRun`), on the same results page, which says what is not kept; if the tab that made the run still shows its results, that tab is shown instead, as it has the responses. Running it again sends the requests as they are saved now, and is not offered when they, or its environment, are gone. Export writes a run as JSON or JUnit XML, and `wayfare-cli` the same. The checks before a run read the scripts' text, so they are hints, and say so.

### Command line

`wayfare-cli run [flags] <collection>` (`cmd/wayfare-cli`, `internal/cli`) runs a saved collection, given by the path of its folder or of a file that Wayfare or Postman exported or, if there is neither, by its name in the app, or one folder of it, without the app, so that its tests can decide whether a pipeline passes. It sends through the same code as the app (`storage.Outgoing`, `core/sending`, `core/runner`), in the order the runner lists requests, with the app's default settings and never the user's own, so every machine does the same. It exits with 0 when all passed, 1 when a request, script or test failed (a 4xx or 5xx status alone is not a failure, as in the app), and 2 when the run could not start or was stopped. A file that cannot be read stops it before anything is sent, as a missing test would look like a pass. An exported file is saved in a private temporary folder, read back and deleted (`internal/cli/source.go`), so its order and names are those of an import. Variables come from an environment (`--env`: its file, or its name in the exported file or the app), `--var` and, for secrets, `--var-env`, which names a variable of the shell; what scripts set lasts for the run, and nothing in the collection's folder is written. The logs of a pipeline are often public, so it never prints an address, header, body, variable's value or a script's log lines; a failed test's message and a script's error are printed, though they may quote the response. `--quiet` and `--verbose` change how much is printed, never this rule. Every run writes a report, as the app's Export does (`store/runs`), a stopped one too: to each `--output`, whose ending gives the format (`.json`, or `.xml` for JUnit), or else as JSON to a temporary file that only the user can read. `docs/cli.md` is its guide for users.

`.github/scripts/cli.sh` builds it: `smoke` runs the collection in `cmd/wayfare-cli/testdata` with it against a local server, as every push does, and `package <version>` packs it for each system, as a release tag does, all on the Linux runner. `release.yml` packs it before the app is built, and each app is built with the name and SHA-256 of these files (`internal/core/extensions/release.json`), so that it can tell the right download from any other; the file is empty in the repository, and must stay so. `ExtensionService` then installs it for the user from Settings → Extensions, at `~/.local/bin/wayfare-cli` or, on Windows, in `%LocalAppData%\Programs\wayfare-cli`: it downloads the file of the app's own version from GitHub, only when asked, refuses one with another fingerprint, and notes in `wayfare/extensions.json` what it wrote. A file in that place that is not in the note is the user's: it is never written over, and Wayfare touches it only when the user asks, after a question. Replace renames it to `wayfare-cli.old` (or `.old-2`, if there is one) and installs the tool; if the tool then cannot be written, the file gets its name back. Delete file deletes it for good. The first install also puts the folder on the user's PATH, and removal takes it out: on Windows in the registry, elsewhere by a marked line at the end of the shell's own file (`~/.zshrc`, bash's or fish's; `store/extensions/profile.go`), which Settings names beforehand. The file is looked for where the user keeps it: fish's under `XDG_CONFIG_HOME`, and zsh's under `ZDOTDIR`, which zsh itself is asked for when Extensions is first opened, as it is mostly set in `~/.zshenv`. A line the user wrote or changed is left alone, an update adds nothing, and the line stays while `~/.local/bin` holds other programs. When the tool is gone but the note says that the PATH was changed (`Store.Leftovers`), Settings offers Clean up, which is the same removal. If the file cannot be changed, Settings gives the line to run. A Flatpak reaches none of these folders, so there (`Sandboxed`) Settings only opens the Releases page. `--version` prints the tag, set as it is built, so it is no copy for `version.sh`.

### Extensions and themes

The catalogue is the folder `extensions/` of the repository, which the app reads from `main` on GitHub (`catalogue.Address`), so a new theme needs no release. Under `wails3 dev` it reads the project's own folder instead, which Vite serves, so that an extension can be tried before it is published. Only Wayfare Dark and Wayfare Light come with the app; every other theme is in the catalogue. The server's list is what is offered: it is asked for as Extensions is shown, never otherwise, and kept for 5 minutes (not at all under `wails3 dev`), as an extension can be taken out while the app is open. When a theme's page cannot be loaded, the list is read again at once. Only installed themes are kept on disk, so they work offline. **The paths in it cannot move once a release reads them**, and a change that older apps could not read goes in a new file beside `index.json`. That file is written by `go test ./internal/core/catalogue -update`, and the same test, without the flag, fails when it is out of date or a manifest breaks a rule. An entry of an unknown type or tool is left out of the list. Each manifest has a `minAppVersion`: an older Wayfare lists the extension but does not install or use it. Only the three numbers count, so a beta is as new as its release, and a build that is not a release takes everything.

A theme is a JSON file (`docs/themes.md` has its format), kept as it was given in `wayfare/themes/<id>/`, where the user may also put one by hand. It is untrusted: its id and its hex colours are all that reaches a style rule, so it can hold no CSS, and text that cannot be read on its grounds is refused, as the user could not find the way back. Go checks it each time it is read. The screen (`themeRule`) works out the colours it leaves out. Settings keep a theme's id as `darkPalette` or `lightPalette`, and one that is gone or cannot be used is drawn as Wayfare's own, never as an error, so that a deleted folder does not reset the settings. An icon is a WebP or a PNG, WebP for those we make (`docs/themes.md` says how), and never an SVG: released apps leave a theme with one out of the list. The pictures of the tools are SVGs, as they are built into the app and no manifest names them. An icon at an address, which only a file from outside the catalogue may have, is downloaded once by Go as the theme is installed: the screen never asks that server.

The catalogue only describes the command line tool. What is downloaded, and its fingerprint, are built into the app (see "Command line"), so a change to the catalogue never changes what runs on a computer.

### Updates

The app looks for a new version 5 seconds after it starts and then once a day, unless the user turns that off (`checkForUpdates`, a switch in About), and at once from Check for updates in About. It reads one file, `update.json`, from a release on GitHub, sending its version and system and nothing else. Nothing is downloaded, and the app is not restarted, until the user asks. A failed check is shown only to a user who asked for it.

`update.json` also holds the day of the release and its notes (`.github/release-notes.md`), so showing them asks nothing more of the network. `lib/releaseNotes.ts` reads their first line, `# ` and a title, and the list under `## New since …`; the frontend's tests fail when the file has either missing. About shows the title, and What's new the list, as text, with links only to `https:` pages. The same file is built into the app (`__RELEASE_NOTES__`), so What's new beside the version in About shows the notes of the version in use, offline too. While there is a new version, About has a green dot in Settings' sidebar. The status bar's button says how far the update is, and only opens About, where it is downloaded, cancelled and restarted into.

Which release that is follows the channel the user picks in About (`updateChannel`). Stable, the default, reads the newest full release, at an address that GitHub keeps for it. Beta offers the newest version of either kind, so a full release reaches a beta user too. No address leads to the newest beta, so the app asks GitHub's API for the list of releases and compares their tags (`updates.Newest`): `v1.2.0` and `v1.2.0-beta.1` count, any other suffix does not, nor does a draft or a release with no `update.json`. The API answers 60 times an hour for one network, and the check says so when it is refused; Stable never asks it. Changing the channel looks again at once, and it cannot be changed while a version is downloading or waits for a restart. An older version is never installed, so leaving Beta keeps the beta until a newer full release.

The work is done by Wails' updater (`pkg/updater`, without its window): it unpacks the new version beside the app, and as the app quits a second copy of the program (`updater.HandleHelperMode`, the first line of `app.Run`) swaps the two and opens the new one, or puts the old one back if the new one is damaged. `internal/services/updates` drives it and pushes each change as `updates:status`, which the status bar's button and About both show, so a download goes on when Settings is closed. A version that was downloaded but not restarted into is deleted as the app quits. Restarting asks first if something would be lost (see "Open tabs and quitting").

**Only a file signed with Wayfare's private key is installed.** The app holds the public key (`internal/core/updates/update.key.pub`). The private one is never in the repository: it is the secret `UPDATE_KEY` of the `release` environment on GitHub, with a copy kept by the owner. If it is lost, no installed app can update itself again. `.github/scripts/update.sh`, run by `release.yml`, signs the macOS zip, the Windows zip and the AppImage, writes `update.json` and checks it against the public key. The macOS zip must hold no `._` files, which `ditto` makes of the Mac's file attributes: the updater would unpack them into the app and break its signature.

Some copies cannot replace themselves (`updates.Obstacle`): one from the `.deb` or `.rpm`, whose files belong to the system, one in a folder the user may not change, and one that macOS runs from a read-only copy because it was never moved in Finder. About then says why and how to install the version by hand (`lib/updates.ts`), and downloads nothing. A Flatpak is updated by Flatpak, and a build that is not a release has no updates: neither ever checks.

### Agents

`internal/services/agents` is an MCP server inside the app, with which an AI agent uses Wayfare by itself: 24 tools, a file for each group (`look`, `send`, `run`, `build`, `variables`, `undo`). It is disabled by default, listens on `127.0.0.1` alone, and each call needs one of its keys, and a call from any web page is refused (`door.go`). The tools call the other services, so an agent's work goes the same way as the user's, and none of them has a file path of the disk as input. `docs/mcp.md` is the guide for users, and `docs/agent-safety.md` says what agents can and cannot do. **A new tool keeps every rule there, and has a test that tries to break it**, through the SDK's own client.

- **Servers.** `engine.Request.Allow` is asked before each request that goes on the wire, a redirect and a token request too, so nothing goes around the list of servers (`agentrules.Servers`). The list is filled when the server is first enabled, and only the user changes it. The servers of a file that an agent imports are put before the user at once, under those asked for. A server named in a protected environment is refused, whichever environment is used. All names of this computer (`localhost`, `127.0.0.1`, `::1`) count as one server, at any port.
- **Secrets.** What a tool answers, its errors too, passes the mask (`AgentService.mask`), which knows the Secret values, the typed secrets, and what each send carried (its credentials and cookies). Only names and paths do not, as a path must work when it is given back. A request is shown with `[secret]` in place of one, and `edit.apply` puts the real one back when the field comes back as it was read.
- **Changes.** Each change of saved work goes through `AgentService.change`, which copies the files first (`store/agents.Changes`), keeps only what differs, and marks the requests with the agent's name. A folder's or collection's rename is undone by the opposite rename. A file that was changed since is not put back, but for an environment, where each variable is looked at by itself (`environment.UndoIn`), as a login saves its token there; one protected since is left alone. The newest 200 are kept, each a file of `wayfare/agent-changes/` (with a `version`); one that cannot be read is set aside, as `2-unreadable.json`, and the call that met it says so.
- **Enabling it** is not turning it on. Its page in Settings → Extensions only enables and disables the feature (`AgentService.Enable`), which the row in the sidebar follows; Manage there opens the same dialog as the row. The first time, a key is made and the list of servers filled, so that an agent can be set up and the list changed before the server is on. Disabling turns the server off and keeps the rest of its setup, and enabling again leaves it off.
- **Turning it on** is done by the switch in the dialog (`AgentService.Turn`, refused while it is disabled). The dialog has Status (the switch, what agents do now, with Stop, and until it was first turned on, what to know before and the servers that the list starts with), Connect (what to copy for each agent, the port, the keys), Servers (the list, those that agents were refused, how much they sent in the hour) and Changes (Undo). There are up to three keys (`MaxKeys`), so that each agent can have its own; each has a name, which the user gives as it is added, and is hidden on screen until its eye is pressed, and the screen asks Go for it only then or to copy it. The last one cannot be deleted. `Start` is called after `application.New`, so that a second copy of the app has exited and does not take the port. A port that cannot be used never stops the app: the dialog says so.
- **Turning it off** ends every call, a run included, and so does disabling it, or a new port. Deleting a key ends only the calls that came with it (`Activity.Key`). The screen asks first while a call goes on, or if the last was less than a minute ago (`lib/mcp.ts`).

### Console

The console, a panel under the work area beside the sidebar (the status bar's Console button, ⌘/Ctrl ⌥/Alt C, or the command palette), lists every send, single or a run's, as it really went. `engine` records each request on the wire, the first and one for each redirect (`Response.Hops`): its headers as written, the ones net/http adds and the cookies included, and the answer's. A send that fails keeps the hops that went, the last perhaps with no answer; one that failed before its headers were written holds those it carried. After each send that ends, failed or not (a cancelled one is not), `RequestService.Execute` reports a `ConsoleEntry` as the `console:entry` event: the method, URL and body with variables filled, the response with its hops, the scripts' lines, each with its level (`script.Log`: log, info, warn, error, debug), and the tests they ran (`Results`). A request row shows how many tests passed ("3/4") just before its status, tinted as the response's Tests tab is (`lib/tests.ts`, tested). A body is cut to 32 KB (`requests.MaxConsoleBody`), one that is not text is left out, and a file sent is named, never read. A pill on each request row says who sent it: "You", or the name of the agent, or "MCP" if it gave none (`requests.ByAgent` puts the name in the context). It holds secrets as sent (tokens, cookies, keys), so it is never written to disk, exported or kept: `console/console.ts` holds the newest 500 sends (`lib/console.ts`, `MAX_ENTRIES`) in memory, and they are gone when the app closes. A send's rows are its Before script's lines, the request, then its Tests script's lines and error; a filter keeps All, Requests, Logs or Errors and looks for text in any case (`lib/console.ts`, tested). Every request row opens, and shows each hop's request and answer, each box folding on its own (the Response starts folded): the first line and the headers, set apart, then the body laid out for its type and coloured in a read-only `CodeEditor` (`lib/console.ts` keeps the parts of each message apart; copying gives them as they were sent); one that never reached the wire (its Before script or a variable failed) shows its method, URL and body. Under them are the tests its scripts ran, each passed or failed with its reason, as the Tests tab lists them (`TestRow`). A failed send lies on `danger-tint`, as a run's failed step does, and says why at the foot of what it opens to. Rows open to different heights, so the list is not windowed; the cap keeps it bounded. The panel is built once and kept while closed, so opening it is quick and its filter and opened rows stay as they were left.

### Response bodies

A response's `Body` holds its first 1.5 MB as text (`engine.PreviewBytes`), what the screen shows at first, and `Shown` how many bytes that is. The rest is then read from Go by itself, in pages of 4 MB (`BodyService.Read`, which takes a form: `raw`, `pretty` or `hex`), up to 32 MB, what the editor is given, while the badge at the foot of the body says so; past that, Save body writes the whole of it to a file, and Filter still covers all of it. A JSON body longer than its first page is indented by Go (the `pretty` form), as a stream, into a copy that the store keeps with the body and removes with it. What is shown is worked out in `response/bodyView.ts`, plain functions with tests: the views a response offers, the form each reads from Go (as sent, the indented copy, or hex: a `BodyForm`, each with its limit), and the text, its language, and whether it is partial; any other type (HTML, XML) is indented in the webview, all of what is read of it (30 MB of markup takes under half a second). Find (⌘/Ctrl F with the focus in the body, or the menu button over it, which also holds Copy and Save body) searches the text the editor is given, as far as it is read (`lib/find.ts`), from a box in its top right corner, and marks every hit, Postman's way; the box says when that is only part of the body, and the search runs again when the rest arrives, without moving the body. For JSON, Filter takes a JSONPath (`$`, `.key`, `['key']`, `[n]`, `[*]`, `..key`, `..*`; no filters such as `[?()]`) in a bar under the body, whose result, up to 32 MB, is shown in place of the body until cleared; Go filters the whole kept body as a stream (`BodyService.Filter`, in `internal/core/bodytools`). The whole body, up to 200 MB (`engine.MaxStored`, where the download stops), is written as it arrives to a file of `internal/store/bodies`: in a folder of the system's temporary folder that only the user can open, under a random id. It lasts only while a tab shows its response: `response/bodies.ts` releases it when the response is replaced or the tab closes, the folder is removed when the app quits, and one a day old is removed at the next start. A run releases each body after its step. Only a picture (not SVG, which can hold a script) or a PDF is served from it, at `/bodies/<id>`, with a policy that loads nothing (and for a picture, a sandbox: WebKit draws no PDF in one); the Preview of such a response draws it. Go says what a body is (`Response.Kind`: `text`, `binary`, `image` or `pdf`, from its first bytes and type, `bodytools.KindOf`). A `binary` one, data that is not text, opens in Hex, which pictures and PDFs also offer beside Preview: a hex dump read from Go (the `hex` form, pages of 2 MB) all at once, up to 8 MB of the body, with the badge saying so while it is read; past 8 MB, Save body. A read-only `CodeEditor` breaks a line longer than 10,000 characters, such as a minified body's one line, into rows (`CodeEditor/lines.ts`), as CodeMirror stalls on a line of millions; copying a selection gives the text as it was sent, and saving and searching use it too.

### Environments and variables

An environment is a set of variables, a YAML file with a `version` under `wayfare/environments/` — beside the collections, never inside them, as they hold keys. Go fills `{{name}}` into the URL, headers, body, form fields, token, Basic auth, API key and OAuth 2.0 fields as a request is sent (`engine.Fill`), never into the paths of files. One with no value is not sent, except in a body, where braces may be meant.

A script's `wa.environment.set` is written to the active environment's file, so an imported script can change a variable such as a base URL: the Tests tab always lists the variables a script changed. Collection and global variables set by scripts have no file and last until the app closes; the Environments dialog lists them, editable, with a Clear variables button in the footer.

Environments are shared by every collection. The Environments dialog edits an environment's variables in a table, or as one JSON object of names and values (Edit JSON, `lib/envJson.ts`, tested: a Secret value shows as a marker that keeps it, and off and Secret stay as they were); files come and go through the Import and Export dialogs (`internal/formats/envtransfer` reads and writes the environment formats). A variable can be a Secret: its value is hidden on screen until the eye is clicked, and an export leaves it out, but every other value is in it, so say so. What is read is untrusted, and a wrong format is refused by name, never guessed. The Environments dialog can duplicate an environment, and marks the one in use with an Active pill. An imported one is not put to use until the user chooses it.

Secret values are encrypted in the file (`encrypted` in place of `value`), in every environment. Only `internal/store/environment` knows: it encrypts as it writes and decrypts as it reads, so the rest of the app and `wayfare-cli` work with plain values. The key is random, made when the first Secret is saved, in `wayfare/secrets.key`, which only the user can read. So an environment's file that is shared or copied alone gives no secret away; whoever has the key's file too, such as a program the user runs, can read them. A damaged key is never replaced. A value that cannot be decrypted, as on another computer, counts as having no value: its row says so, `wayfare-cli` names it, and a save keeps its encrypted text (`Variable.Locked`) until a new value is typed. Files of version 1, and Secret values typed into a file by hand, hold plain text: listing the environments, which the app does as it starts, encrypts them (`EncryptPlain`), and `wayfare-cli` only reads them. The same key encrypts the secrets typed in requests.

An environment can be protected (`protected` in its file, a switch in the dialog), for one to be careful with, such as production. While it is in use, Send is red and names it ("Send to Production"), a red line runs under the title bar and the environment picker shows a shield; a runner tab's run buttons are red by the environment that run uses, which may be another. It is a warning only: nothing is stopped or asked. A duplicate keeps it, and exports and imports do not carry it.

## Frontend

Each rule below is one line; `docs/frontend-skills.md` and `DESIGN.md` explain them.

### Solid 2 has changed — do not trust your training data

Solid 2 breaks with 1.x, and it is not React. Before writing a component, read `frontend/node_modules/solid-js/CHEATSHEET.md`. The mistakes that matter most:

- DOM APIs come from `@solidjs/web`; stores come from `solid-js`.
- Setters are batched: do follow-up work inside the same setter, not in a read after it.
- Store setters take a draft: `setState((s) => { s.activeId = id; })`.
- `createEffect(compute, apply)` takes two functions; setup goes in `onSettled`, which returns its cleanup.
- Never destructure props; read `props.x`, and forward the rest with `omit`.
- ARIA states are strings: `aria-selected={on ? 'true' : 'false'}`.
- Derived lists use `<For keyed={false}>` or `keyed={(x) => x.id}` (the item is then an accessor).
- Conditional classes use the array or object form: `class={['a', {b: on()}]}`.
- Dev-mode console warnings from Solid are real bugs; fix them.

### Building from a design

- A design image is replicated exactly: layout, spacing, padding, alignment, proportions, font sizes and hierarchy, colours, radius, borders, and every visible element. Do not approximate or simplify unless asked.
- Where a design conflicts with `DESIGN.md` (for example a method colour), follow `DESIGN.md` and say so.
- What the image shows is built exactly; behaviour it does not show starts as the smallest working slice.

### State

- Shared state lives in `request/store.ts` (open requests, a Solid store), `settings/settings.ts` (the user's settings) and the feature modules (`environments.ts`, `history.ts`, `tool.ts`, `themes.ts`, `themeActions.ts`, `catalogue.ts`, `updates.ts`, `mcp.ts`, `runner.ts`, `keptRuns.ts`, `collections.ts`, `cookies.ts`, `dialogs.ts`, `console.ts`), and changes only through their exported actions. A new feature with shared state gets its own folder and module like these. A module that imports `store.ts` (`saving.ts`, `reloading.ts`, `keeping.ts`, `editing.ts`, `cookies.ts`, `curl.ts`, `collectionFiles.ts`, `runner.ts`, `updates.ts`, and in `shell/` `leaving.ts`, `menus.ts`, `commands.ts`, `shortcuts.ts`, `tabStrip.ts`) is never imported back by it, so the store exists before their module-level effects run.
- Local UI state (selected section, search text) is a signal in the component that owns it.
- Anything that must survive a restart (collections, environments, history, settings) is stored by Go on disk, never in `localStorage`.
- Do not add a state-management library.

### What a screen shows

- Every view that waits on Go has four states: loading, error, empty and filled.
- There is no sample data: show an empty state until a feature has real data. Never invent data and present it as the user's.
- Errors from Go start in lower case. Show one as a sentence where the user acted, in `ErrorText` under the field, form or list; where there is no form, open a notice with `failed(title)` from `dialogs.ts`. Never swallow one, and never show a stack trace.
- UI text is plain and short, in full sentences with a full stop for messages ("Could not save.") and sentence case for labels and actions ("Delete a history entry"). Say what happened and what the user can do, without jargon or exclamation marks.

### Design and styling

The full tokens and component guidelines are in `DESIGN.md`.

- Use the token utilities (`bg-surface`, `text-muted`, `border-border`, `p-4`, `rounded-md`, `type-body`); never hardcode a hex value or font stack. Tailwind's default colours and text sizes are switched off.
- Arbitrary values (`h-[26px]`) only for the layout sizes listed under "Layout" in `DESIGN.md`, never for colour, type or radius. A size used in more than one place becomes a token or a component prop.
- Use the components in `design-system/`; `design-system/index.ts` lists them all. Reuse before building new. A feature imports from `design-system` itself, never from a file inside it, except `tokens/motion` and `theme/themeRule`, which `settings.ts` and `themes.ts` need without the components.
- **Features arrange; the design system looks.** A feature's component sets only layout classes (flex, gap, padding, size, overflow, position, truncation, alignment). Colour, type, borders, radius, backgrounds, shadows and opacity come from a design-system component or a class it exports (`textLook`, `listRow`, `stripTab`). `src/styles.test.ts` fails on a feature file that sets a look; when one is missing, add a component or a prop to the design system.
- A pattern used by several screens becomes a design-system component, not a copied class string.
- Tokens are set in `design-system/tokens/*.css` and, for colours, `design-system/theme/dark.css` and `light.css`, and reach Tailwind through `design-system/theme/globals.css`. Keep them, `tokens/tokens.json` and `DESIGN.md` in step: `tokens/tokens.test.ts` fails until they agree.
- A new token or component goes into `design-system/` and `DESIGN.md` together. A component gets a folder of its own under `components/`: its props and variant types in `Name.types.ts`, its maps of classes in `Name.styles.ts`, and an `index.ts` that exports what is public.
- Style with Tailwind classes in the component. There is no app stylesheet.
- Write class names out in full (`text-method-get`, not `` `text-method-${m}` ``), or Tailwind cannot find them.
- Do not pass a class that conflicts with one a component already sets; add a prop (`size`, `variant`) instead.
- Inline styles only for values computed at runtime (for example timing bar positions).
- One primary button per view.
- Status is never colour alone: always a label ("200 OK", not a green dot).
- Method colours are fixed (GET, POST, PUT, PATCH, DELETE, OPTIONS); other methods use `text-muted`.
- Monospace (`--font-mono`) for anything a developer copies: URLs, headers, JSON, IDs, file paths.
- Dark first; every screen must also work in the light theme, and in every palette of each (`data-theme` on `<html>`, an id in `tokens.json`).
- Focus: `focus-field` (muted) on text fields, `focus-ring` (full accent ring) on everything else. Never remove an outline without replacing it.
- Icons: soft and rounded, from `design-system/icons/Icon` (Lucide shapes, 1.5px line, `currentColor`); add a new one there. No inline icon SVG elsewhere (the logo apart).

### Desktop

**Window**

- Minimum window 960×600 (set in `internal/app`); the layout must hold from there up.
- The top bar is the title bar, dragging by `--wails-draggable: drag`; anything in it that is clicked or typed in sets `--wails-draggable: no-drag`.
- macOS uses a hidden inset title bar, so the bar keeps 88px of left padding for the native window buttons. On Windows and Linux the window is frameless and the bar ends with `WindowControls`.
- File pickers and system dialogs come from Wails, opened in Go through `internal/services/files` (`PickToOpen`, `PickToSave`). In-app tasks, such as Settings, use `Modal`.

**Keyboard and menus**

- Every action is reachable by keyboard; tabs move with the arrow keys (`role="tablist"`).
- Start from native elements (`<button>`, `<input>`). A custom control, such as `Dropdown`, provides its own keyboard behaviour.
- Shortcuts are shown with the platform's modifier (⌘ on macOS, Ctrl elsewhere). `shortcuts.ts` holds every shortcut: the window-wide ones run from there, and Settings lists them all from it. Menus, commands and tooltips show its `Key` names, and a focused row matches its keys with `isRenameKey`, `isMoveKey` and `isDeleteKey`. Read it before adding one, and add a new or changed one there.
- Right-click menus are our own `ContextMenu`: give an element `data-menu` and add its items in `menus.ts`. Offer only actions that work.

**Density and selection**

- The layout is deliberately dense; keep to the sizes under "Layout" in `DESIGN.md`.
- UI chrome cannot be selected. Add `select-text` to text a developer would copy (inputs, `pre` and `code` already are).

### Security

- Response bodies, headers, collection files and anything imported are untrusted: put them on screen as text (JSX text, `textContent`, `CodeEditor`), never with `innerHTML`.
- `HtmlPreview` is the one place a body is drawn as HTML: an `iframe` with an empty `sandbox` and a policy that loads only styles, images and fonts, from the server that answered. The one exception is the user's: when the page has pictures on other servers, a note says they are not shown, and its Show images lets in pictures over HTTPS from any server, for that page only, never by default (loading them tells those servers the page was opened). Never loosen either otherwise.
- Requests to the APIs being tested are sent from Go, never with `fetch` (see "Go ↔ frontend").

### TypeScript

- Strict, no `any`. `strict` and `noImplicitAny` stay on in `frontend/tsconfig.json`; never loosen the compiler to make an error go away.
- Keep types next to the code that owns them until they are shared.
- A value that comes from Go uses the generated binding (`Theme`); do not declare it again.
- No bare strings that code depends on:
  - A fixed set of values shared between files, or listed at runtime, is a string `enum` (`Method`, `AuthType`, `Table`, `Menu`). Export it from the file that owns it.
  - A single value (a message, a default, a marker) is a named constant (`NEW_NAME`, `SEPARATOR`).
  - Build a repeated string with one helper (`panelId`, `shortcut`).
  - Leave as written: UI text used once, class names, DOM names (events, keys, roles) and literal unions TypeScript already checks, such as `variant="primary"`.

### Looking at the result

For a UI change, look at it before calling it done:

1. Run `wails3 dev` and open the screen you changed.
2. Try it with the keyboard alone, and check that focus is visible and lands somewhere sensible.
3. Switch the theme in Settings (⌘/Ctrl ,) → Appearance → Theme, and check it in Dark and in Light, in Wayfare's own colours and in an installed theme or two far from them, such as PyCharm Dark and Spotify Dark (the dropdown under its card). `wails3 dev` lists the themes of the project's own `extensions/`.
4. Shrink the window to its 960×600 minimum and check that nothing overlaps or is cut off.
5. Check the dev console for Solid warnings.

## Go rules

- `gofmt`, handle every error, return errors to the frontend rather than panicking, no global mutable state outside services.
- Never put secret keys in the app. Tokens a user enters stay on their machine.

## Validation

Run before declaring a task done:

```sh
wails3 build      # first: the Go code embeds the built frontend (frontend/dist)
gofmt -l .        # prints nothing
go vet ./...
golangci-lint run # 0 issues
go test ./...
(cd frontend && npx tsc --noEmit)
(cd frontend && npx biome lint)
(cd frontend && npm test)
```

For UI changes, also look at the result (see "Looking at the result").

`.github/workflows/build.yml` runs these on Linux alone for a push to `main` or a release branch, or for a pull request, as that runner is the cheapest. A `v*` tag starts `release.yml`, which calls `build.yml` to run them on macOS, Windows and Linux and package the app, then drafts a release. So a fault that only macOS or Windows has shows up at the release, not before.

### Linux app ID

On Linux the app is `com.aquilox.wayfare`, in `internal/app`, the desktop file, `nfpm.yaml` and the store listing. These must agree: the desktop finds the window's name and icon by it, and a Flatpak may own only names that start with its ID. macOS and Windows use `com.wayfare.app`, which Flathub does not accept as it ends in `.app`.

### Version

The version is decided in one place, `build/config.yml`'s `version`, which the About screen shows. The installers' tools read their own files under `build/`, so each holds a copy in its system's form: macOS's plists the numbers alone (`1.2.0`), Windows' fixed version and manifests four numbers (`1.2.0.0`), the rest as written (`1.2.0-beta.1`). The store listing's release date is set with it. Never edit a copy by hand: `.github/scripts/version.sh set <version>` writes `build/config.yml` and every copy, and its list is the one place a new copy is added. Never use `wails3 update build-assets` for this, as it also resets the Linux desktop file, the package's licence and the Windows manifest. `.github/scripts/version.sh check [tag]` checks the copies agree; CI runs it, and a release tag must be `v` + the version.

## Documentation

The docs are `AGENTS.md`, `DESIGN.md`, `README.md`, the guides `docs/cli.md`, `docs/scripts.md`, `docs/themes.md`, `docs/mcp.md` and `docs/agent-safety.md`, the privacy policy `docs/privacy.md`, the skills docs in `docs/` and the architecture book in `docs/architecture/`. Code changes and the docs that describe them go in the same change.

- **Update what the change makes false.** A new service, package, store file, setting, shortcut, token or component goes in the doc that lists it (the architecture tree and sections here, `DESIGN.md` for the design system, `README.md` for what a user sees). Remove what no longer holds; a wrong doc is worse than a missing one.
- **Write facts, not history.** Say how the app is now, not how it changed ("Tokens are never written to them", not "Tokens are no longer written"). The commit message holds the history.
- **The guides are on the website too.** The app and `README.md` link to `https://wayfare.aquilox.com/wiki/<name>/`, which has a page for each guide and the privacy policy (`frontend/src/lib/links.ts`). So a guide that is renamed, or the heading "Making a theme", breaks a link in the versions already installed.
- **One home for each fact.** Say it in the one doc it belongs to and link to it from the others; do not copy it. Where docs disagree, this file wins.
- **Write like a good book.** A doc is read from top to bottom, so it tells a story in order: where things stand, what we want, how we get there. Each part opens with a sentence or two that says what it is about, then the detail. Use paragraphs to explain and lists only for things that really are a list.
- **Use easy language.** Write for a developer who is new to this project and may not read English as a first language. Short sentences, common words, one idea in each sentence. Explain a technical word the first time it appears ("a benchmark, a test that measures speed"). Prefer "use" to "utilise", "so" to "therefore".
- **Say why, briefly.** A rule with no reason gets broken, so give the reason when it is not obvious. Keep to what a reader needs to act: no filler, and no advice that does not apply to this app.
- **Name things as they are in the code.** Files, packages, commands and settings are written in `code` style, exactly as spelled, and each one named must exist. Check before you write it.
- **Layout.** Headings in sentence case; lists for rules and steps, a table for lookups, a code block for commands. Say what a command does, not only the command.
- **Keep the numbers in step.** The commands under "Validation" and the stack list are repeated in places; change them together. The version is set with one command (see "Version").
- **No new doc without a need.** Add to an existing doc before creating one. A plan document ends in `-plan.md` and stays local (see "Git").

## Git

- Commit only when the user asks you to. Never on your own, not even at the end of a task.
- Build every new feature on its own branch, `feature/<short-name>`, created from an up-to-date `main` before the first change. Merge into `main` only when asked.
- Release from a release branch, never from `main`: `release/<version>`, such as `release/1.2.0`, created from an up-to-date `main`. The version, the release notes and the last fixes go there, and the tag is made on it, so that `main` can move on meanwhile. Once the release is published, merge the branch into `main`.
- When asked to commit a feature built in phases, make one commit for each phase.
- Do not add Claude as a co-author.
- Plan documents end in `-plan.md` (for example `docs/requests-plan.md`), so `.gitignore` keeps them out. They stay local; never commit them.
