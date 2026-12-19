# Architect skills

How to plan a Wayfare feature that crosses Go and the frontend, and how to finish it.

`AGENTS.md` holds the rules and wins where this file differs. `docs/go-skills.md` and `docs/frontend-skills.md` cover writing each side.

## Before writing code

### Define done

Write down, in a sentence or two, what the user will be able to do, and how it will be checked: a Go test, a `lib/` test, or a step in `wails3 dev`. For a larger feature, keep this in a `docs/<name>-plan.md`, which is never committed.

### Find the hard-to-reverse decisions

Most choices are cheap to change; decide them fast. These are not, so think them through and tell the user before building. The ones under "Ask first" in `AGENTS.md` need the user's yes.

- **The format of a file that holds the user's work** (saved requests, environments, history, runs). Users keep these files. A change raises the `version` and needs a migration. Settings are not in this list: a setting missing from the file falls back to its default.
- **What is kept, and what is left out.** Once a token or a response is written to disk, it cannot be taken back. Decide up front what never reaches a file.
- **Import and export formats** (Postman, Bruno, curl, JUnit). Other tools read them, so follow their format, not ours.
- **A service method or event the frontend calls.** It becomes a generated binding; renaming it touches both sides.
- **A new library**, in Go or npm.

### Decide the interface first

Before the insides, fix the contract between Go and the frontend:

1. The Go types the frontend sees, with their JSON names and doc comments. They become `frontend/bindings`.
2. The service methods, what they return, and the errors the user may read.
3. Any event Go pushes (like `run:step`), registered with `application.RegisterEvent[T]`.
4. Which frontend module owns the state (`store.ts`, `settings.ts` or an area module), and the actions that change it.

With that settled, the work is filling in the blanks on each side.

### Break it into pieces, in this order

1. Logic in `internal/core/<area>/` (or `store/` for what is kept on disk, `formats/` for another tool's format), with tests and no Wails imports.
2. A thin service in `internal/services/<area>/`, registered in `internal/app`; then regenerate the bindings.
3. Pure helpers in `frontend/src/lib/`, with a `.test.ts` beside each.
4. The state module and its actions, in the feature's folder.
5. The components, with loading, error, empty and filled states.

Skip the pieces a feature does not need. If a piece cannot be described in one line, the feature is not understood yet.

### Name the risks

Note what could go wrong: untrusted input (an import, a response, a script), long work that must be cancelled, a send whose timing must stay true, a layout that must hold at 960×600. Time-box any exploration, such as reading the Wails source, and come back with an answer.

### Start with the simplest thing that works

Build the smallest slice end to end, then add to it. Add a setting, an option or an abstraction only when the simple version is not enough.

## While building

- **Keep it running.** Never stay long away from a state where `wails3 dev` starts and the tests pass. Build one piece, check it, then the next.
- **Small steps.** Each step leaves the app working, so a mistake is small and easy to find.
- **Read the error.** Most bugs are explained by the message from Go, the type checker or the dev console. Read all of it, and follow the stack.
- **Plain over clever.** If a reader has to stop to work out what code does, rewrite it plainly. Save cleverness for the problems that need it (timing, scripts, parsing).
- **Easy to delete.** Keep each area in its own package, service and module, talking through types rather than reaching into each other. A feature that can be removed by deleting its files is well bounded.
- **Make the change easy, then make the easy change.** If a feature is hard to add, refactor first, as its own step, then add the feature. Refactor only what the feature needs.

## Done: the quality gates

Every feature passes these. The checklists in the Go and frontend skills docs add the checks for their side.

- [ ] What "done" meant is true, and was checked.
- [ ] The commands under "Validation" in `AGENTS.md` pass.
- [ ] Edge cases are handled: empty, missing file, cancelled, wrong format, very large.
- [ ] Tests describe the behaviour, so a reader learns from them what the code is meant to do. Untested logic is not done.
- [ ] For a UI change, the screen was looked at (see "Looking at the result" in `AGENTS.md`).
- [ ] `AGENTS.md`, `DESIGN.md` and the skills docs still describe the code; if not, they are updated in the same change.

## Reviewing a change

Review as if you will maintain it alone:

- **Correctness:** does it do what was asked, including the edge cases?
- **Clarity:** is it plain, in the right place, and following the existing pattern?
- **Security:** does untrusted input stay text on screen, and never supply a token or a file path? Is anything secret written or logged?
- **Shape:** is the service thin, the logic tested, the state owned by one module?

"It works" is needed, but not enough. Report only problems that matter here; leave out general advice that does not.

## Working as an agent

- Read what the task needs, not the whole codebase.
- Treat your first version as a draft, and review it as if someone else wrote it.
- On a long task, keep progress in the plan file, not only in memory.
- When something goes wrong, stop and say so rather than piling fixes on top.
- A problem you notice outside the task: tell the user. Do not fix it in the same change.
