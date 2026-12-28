# Go skills

How to write Wayfare's Go side.

`AGENTS.md` holds the rules and wins where this file differs. Plan the feature first with `docs/architect-skills.md`.

## The job

Turn a feature into small, idiomatic Go that is tested without a window and exposed to the frontend as a Wails service.

- Go does the work: HTTP requests, timing, scripts, file access and persistence. The frontend only draws and handles input.
- This is a desktop app on macOS, Windows and Linux, so server concerns do not apply: no HTTP server (the one for AI agents, on this computer alone, is `internal/services/agents`), no gRPC, no database, no microservices, no Kubernetes, no metrics endpoint. Files under the user's config folder are the storage.

## Before writing code

1. Read the Go and Wails versions in `go.mod`. Use what that Go version offers (`os.Root`, `slices`, `maps`, range over int) and nothing newer.
2. Before touching a Wails API, look it up (see "Wails v3 has changed" in `AGENTS.md`). Never write it from memory.
3. Find the closest existing service or `internal/` package and follow its pattern. `internal/services/settings` is a small service; `internal/store/history` and `internal/store/storage` show file storage; `internal/core/engine` shows plain logic with tests.

## Where code goes

- **`internal/core/`, `store/`, `formats/`:** the logic, in plain Go with no Wails imports, so it runs in tests. `core` is the logic itself (`engine`, `script`, `sending`, `runner`), `store` what is kept on disk (`storage`, `history`…), `formats` other tools' formats (`curl`, `postman`…). One package per area. A package comment says what it holds and that it knows nothing about the app. `core` imports none of the other groups, `store` only `core`, `formats` `core` and `store`; Only `services` and `app` import Wails. `internal/layers_test.go` checks both.
- **`internal/services/<area>/`:** the Wails service, a thin layer that turns frontend calls into calls on the packages above, and pushes events. Keep its methods short. It has a `New(...)` constructor. A method that only another service calls is exported, so mark it `//wails:ignore`, or the frontend gets a binding for it. Keep the service's struct name (`CollectionService`), as the binding's name comes from it.
- **`internal/app/`:** creates the services, registers them with `application.NewService(...)` and sets up the window. `main.go`, the only Go file in the root, just embeds the built frontend and calls it.

Split a file when it grows past one clear job, by area (`internal/core/engine/redirect.go`, `timing.go`), not by kind. Do not add `utils`, `common` or `helpers` packages.

## Questions for the Go side

The plan in `docs/architect-skills.md` fixes the interface and the order of the work. On the Go side, also settle:

- **Data:** the types the frontend sees. They become the generated bindings, so name them and their JSON fields with care, and comment each field.
- **Storage:** whether it is kept, where (a file under `wayfare/` in the config folder), in what format, with a `version` if it holds the user's work, and what is left out (tokens, secrets).
- **Errors:** what can fail and what the user should read when it does.
- **Concurrency:** whether it runs long (a send, a run), how it is cancelled, and what it pushes to the frontend while it goes.
- **Untrusted input:** whether it reads an imported file, a response or a script, and what must never be taken from it.

## Idiomatic Go

- `gofmt` everything. Clear names over short ones, except in small scopes (`i`, `s`, `err`).
- Accept small interfaces, return concrete types. Define an interface where it is used, and only when there are two implementations or a test needs one.
- Make the zero value useful where it can be (`history.Store{Dir: …}`).
- A fixed set of values is a named string type with constants (`Theme`, `ThemeDark`). A single value code depends on is a named constant (`RunStepEvent`, `Max`).
- Generics only when they remove real repetition. Do not reach for them first.
- No global mutable state outside services. No `init` that does work, except `application.RegisterEvent` in the service's file.
- Comments say why, or what a value means (`// Timeout is how many seconds a request may take; zero sets no limit.`). Every exported name has a doc comment, the methods that satisfy an interface (`Error`, `UnmarshalJSON`) included.
- Comments are formal. Each is a complete sentence that starts with a capital letter and ends with a full stop. A doc comment starts with the name it describes, as Go expects, even when that name is in lower case (`// keep puts what a script changed …`). A comment at the end of a line follows the same rule; if the sentence does not fit, put it on the line above. Formal does not mean hard: use plain, common words and standard English word order.

## Errors

- Handle every error. Never `_ =` an error that matters, and never panic on bad input.
- Wrap with context: `fmt.Errorf("read settings: %w", err)`. Test with `errors.Is` and `errors.As`, not by matching text.
- A service method returns the error to the frontend, which shows it to the user. Write it as plain words about what failed, never a stack trace, and never with a token, password or secret in it.
- A missing file is usually not an error: check `errors.Is(err, fs.ErrNotExist)` and return the defaults or an empty list.
- A cancelled send is not a failure: check `ctx.Err()` and report it as cancelled.

## Concurrency

- Anything that may take long takes a `context.Context` as its first argument and stops when it is cancelled. Wails passes one to a service method that asks for it.
- A service shared between calls guards its state with a `sync.Mutex`, locked at the top of the method with `defer` unlock. Keep the locked part short; never hold a lock across a network call.
- Start a goroutine only with a clear owner and a clear end: who waits for it, and what stops it. No goroutine leaks: every one ends when its context is done.
- Push progress to the frontend with a Wails event, registered with `application.RegisterEvent[T]` so its type reaches TypeScript, and emitted with `application.Get().Event.Emit`.
- Run `go test -race ./...` after changing anything concurrent.

## Files and storage

- Everything lives under `wayfare/` in the user's config folder, in folders created with `0o700`, so only the user can read them.
- Open a folder with `diskfile.OpenFolder` (it creates it with `0o700` and returns an `os.Root`) and work inside it, so a name from a collection or an import cannot reach outside (`../`).
- Write a file whole with `diskfile.Write`: to a temporary file first, then renamed over the old one, so a crash never leaves half a file. A file for each collection (history, runs) goes through `diskfile.PerCollection`, with `ReadJSON` and `WriteJSON`; a YAML file of its own (a saved request, an environment) through `diskfile.ReadYAML` and `WriteYAML`. Each refuses a file of another version. A file name made from the user's words goes through `diskfile.Slug`, and `diskfile.FreeName` when it must not take another file's place.
- A file that holds the user's work (saved requests, environments, history, runs) has a `version`. When its format changes, raise it and add a migration that reads the old one. Settings have none: each setting falls back to its default, and a setting whose meaning changes gets a new name.
- Read a file starting from the defaults, so a field missing from an older file keeps its default, and validate what was read.

## Security

What may be taken from an import, and what a script can reach, are under "Saved requests" and "Environments and variables" in `AGENTS.md`. Never add a way out of the script's sandbox. Also:

- Responses are untrusted too.
- Tokens and Secret variables are never written to collection or history files, and never logged. A secret that must be kept is encrypted with `internal/store/secrets`.
- Limit what is read: cap the size of bodies and files kept (`history.MaxBody`), and of anything read from an import.
- Keep TLS verification on by default; it is off only when the user turns it off.

## Performance

A desktop app has one user, so what matters is that a send is timed truly and the UI never waits on Go.

- Time requests with `net/http/httptrace` and keep the timing code free of extra work between the events.
- Do not read a whole large body twice; stream or cap it.
- Reuse the `http.Client` and its transport where the settings allow, so connections are kept.
- Measure before optimising (`go test -bench`, `pprof`). Do not add a library for speed without asking (see "Ask first" in `AGENTS.md`).

## Testing

- Tests sit next to the code (`store.go`, `store_test.go`) and need no window. Test `internal/` packages directly, and services through their methods.
- Name a test for the behaviour it checks (`TestFillsVariables`) and fail with what was got: `t.Errorf("got %+v", got)`.
- Use `t.TempDir()` for files and `httptest.NewServer` for servers. Never touch the real config folder or the network.
- Use table tests when several inputs check the same thing; otherwise keep tests plain and direct.
- Check that a function does not change what it was given, when that matters (a filled request leaves the original alone).
- Do not read the clock or random values deep in logic; pass them in so tests are stable.

## Go checklist

With the quality gates in `docs/architect-skills.md`:

- [ ] Logic in `internal/core`, `store` or `formats`, with no Wails imports, and tests for it; the service stays thin.
- [ ] Every error handled and wrapped; messages are plain and leak no secret.
- [ ] Long work takes a `context.Context` and stops on cancel; shared state is locked; `go test -race ./...` passes for concurrent code.
- [ ] Files written whole, inside an `os.Root`; a file of the user's work has a `version`, and a migration if its format changed.
- [ ] Untrusted input never supplies tokens or file paths.
- [ ] Bindings regenerated (`wails3 generate bindings -ts -i`) if a service changed, and the frontend still type-checks.
