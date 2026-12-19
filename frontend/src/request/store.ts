import {CancelError, type CancellablePromise} from "@wailsio/runtime";
import {createMemo, createRoot, createSignal, createStore, flush} from "solid-js";
import {CollectionService} from "../../bindings/wayfare/internal/services/collections";
import {RequestService, type Sent} from "../../bindings/wayfare/internal/services/requests";
import {Scope} from "../../bindings/wayfare/internal/core/script";
import {FailureKind} from "../../bindings/wayfare/internal/core/engine";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";
import {currentCollection, foldersOf, loadCollections} from "../collections/collections";
import {Method} from "../design-system/method";
import {closeDialog, openDialog} from "../dialogs/dialogs";
import {refreshEnvironments} from "../environments/environments";
import {record} from "../history/history";
import {errorText} from "../lib/errors";
import {withBlank} from "../lib/rows";
import {placeText, readPlace, requestPlace, type Place} from "../lib/savedPath";
import {hasQuery, urlName} from "../lib/url";
import {toSend, tokenOf} from "./outgoing";
import {AuthType, BodyType, RawFormat, type OpenRequest} from "./request";
import {fromFile, snapshot, toFile} from "./saved";
import {settings} from "../settings/settings";

const NEW_NAME = 'New Request';
const NOT_SENT_NOTE = 'Send a request to see the response.';
const SENDING_NOTE = 'Sending…';
const NOT_SENT_TITLE = 'Could not send the request';
const CANCELLED_NOTE = 'Request cancelled.';

// The word a new request's name starts with; a GET with a query has its own.
const FILTER = 'Filter';
const verbs: Record<Method, string> = {
    [Method.Get]: 'Get',
    [Method.Post]: 'Create',
    [Method.Put]: 'Update',
    [Method.Patch]: 'Update',
    [Method.Delete]: 'Delete',
    [Method.Query]: 'Query',
};

/**
 * What a tab is called. One neither saved nor renamed is named after its method
 * and URL, and follows them as they change.
 */
export function nameOf(request: OpenRequest) {
    if (request.path || request.name !== NEW_NAME) return request.name;
    const address = urlName(request.url);
    if (!address) return NEW_NAME;
    const filtering = request.method === Method.Get && hasQuery(request.url);
    return `${filtering ? FILTER : verbs[request.method]} ${address}`;
}

let lastId = 0;

// The call in flight for each tab. Not in the store, as nothing draws it.
const calls = new Map<number, CancellablePromise<Sent>>();

function newRequest(): OpenRequest {
    return {
        id: ++lastId,
        name: NEW_NAME,
        method: Method.Get,
        url: '',
        params: withBlank([]),
        headers: withBlank([]),
        body: '',
        bodyType: BodyType.Json,
        rawFormat: RawFormat.Text,
        form: withBlank([]),
        multipart: withBlank([]),
        file: '',
        auth: AuthType.None,
        token: '',
        pre: '',
        tests: '',
        sending: false,
        note: NOT_SENT_NOTE,
    };
}

function opened(saved: Saved): OpenRequest {
    const request = {...newRequest(), ...fromFile(saved.request), path: saved.path};
    return {...request, snapshot: snapshot(request)};
}

// What a tab nothing has been typed into would write.
const untouched = snapshot(newRequest());

const first = newRequest();
// runner: the runner tab shown in place of the active request, if one is (see runner.ts)
const [state, setState] = createStore({open: [first], activeId: first.id, runner: undefined as number | undefined});

export {state};
export const active = createRoot(() => createMemo(() => state.open.find((r) => r.id === state.activeId)!));

/** Change the active request. */
export function edit(change: (request: OpenRequest) => void) {
    setState((s) => change(s.open.find((r) => r.id === s.activeId)!));
}

/** Change a request by its tab, which may no longer be the active one, or open at all. */
export function update(id: number, change: (request: OpenRequest) => void) {
    setState((s) => {
        const request = s.open.find((r) => r.id === id);
        if (request) change(request);
    });
}

export const show = (id: number) => setState((s) => {
    s.activeId = id;
    s.runner = undefined;
});

/** Show a runner tab in place of the active request. */
export const showRunner = (id: number | undefined) => setState((s) => { s.runner = id; });

/** The directory of a tab's request, saved or not. */
export const placeOf = (request: OpenRequest) => (request.path === undefined ? request.place : placeText(requestPlace(request.path)));

/** Open an empty tab, to be saved beside the request that was selected. */
export function openNew() {
    const place = placeOf(active());
    setState((s) => {
        const request = {...newRequest(), place};
        s.open.push(request);
        s.activeId = request.id;
        s.runner = undefined;
    });
}

/**
 * Where a tab not saved yet would go: the collection that is showing, as saves
 * always go into it, and the folder the tab was started in if that is there.
 */
export function destination(request: OpenRequest): Place {
    const collection = currentCollection();
    const from = readPlace(request.place ?? '');
    return {collection, folder: from.collection === collection && foldersOf(collection).includes(from.folder) ? from.folder : ''};
}

/** Show a saved request, in the tab it already has if there is one. */
export function openSaved(saved: Saved) {
    setState((s) => {
        let request = s.open.find((r) => r.path === saved.path);
        if (!request) {
            request = opened(saved);
            s.open.push(request);
        }
        s.activeId = request.id;
        s.runner = undefined;
    });
}

/** Tells entries apart; an id alone is used again once history is cleared. */
export const entryKey = (entry: Entry) => `${currentCollection()}/${entry.id}/${entry.at}`;

export function fromEntry(entry: Entry): OpenRequest {
    const request = {...newRequest(), ...fromFile(entry.request), name: NEW_NAME, token: entry.token};
    return {...request, snapshot: snapshot(request), entry: entryKey(entry)};
}

/** Nothing in the tab would be missed if another request took its place. */
const isSpare = (request: OpenRequest) => !request.path && !holdsWork(request) && !request.sending && !request.response && !request.failure;

/**
 * Show a request from history: in the tab it already has, else in one that is
 * spare, else in a new one. It is not saved anywhere, and nothing is sent.
 */
export function openEntry(entry: Entry) {
    const filled = fromEntry(entry);
    const place = placeOf(active());
    setState((s) => {
        let request = s.open.find((r) => r.entry === filled.entry && !r.path && !holdsWork(r));
        if (!request) {
            const current = s.open.find((r) => r.id === s.activeId)!;
            if (isSpare(current)) {
                request = current;
                Object.assign(request, {...filled, id: current.id, place: current.place});
            } else {
                request = {...filled, place};
                s.open.push(request);
            }
        }
        s.activeId = request.id;
        s.runner = undefined;
    });
}

/** Open a history entry and ask what to save it as. */
export function saveEntry(entry: Entry) {
    openEntry(entry);
    flush(); // the tab must be there to be named
    void save();
}

/** The tab holds changes that its file does not. */
const isDirty = (request: OpenRequest) => request.path !== undefined && snapshot(request) !== request.snapshot;

/** Closing the tab would lose something. */
export const holdsWork = (request: OpenRequest) => (request.path ? isDirty(request) : snapshot(request) !== (request.snapshot ?? untouched));

const SAVED_FOR = 2000; // ms the status bar says so

/** The tab that has just been written to its file. */
const [justSaved, setJustSaved] = createSignal<number>();
export {justSaved};
let savedTimer: number | undefined;

function announceSaved(id: number) {
    clearTimeout(savedTimer);
    setJustSaved(id);
    savedTimer = setTimeout(() => setJustSaved(undefined), SAVED_FOR);
}

const ARRIVING_FOR = 800; // ms, longer than the entrance of a response

/** The tab whose response has just come in. Only then is it animated, not each time it is shown. */
const [justAnswered, setJustAnswered] = createSignal<number>();
export {justAnswered};
let answeredTimer: number | undefined;

function announceAnswer(id: number) {
    clearTimeout(answeredTimer);
    setJustAnswered(id);
    answeredTimer = setTimeout(() => setJustAnswered(undefined), ARRIVING_FOR);
}

/** An error from Go, which starts in lower case, as a sentence. */
const sentence = (error: unknown) => {
    const text = errorText(error);
    return `${text.charAt(0).toUpperCase()}${text.slice(1)}.`;
};

/** Write a tab to its file, or ask for a name if it has none. */
export async function save(id: number = active().id) {
    const request = state.open.find((r) => r.id === id);
    if (!request) return;
    if (!request.path) {
        openDialog({kind: 'save', id, name: nameOf(request)});
        return;
    }
    const written = snapshot(request);
    try {
        await CollectionService.Update(request.path, toFile(request));
        update(id, (r) => {
            r.snapshot = written;
            r.saveError = undefined;
        });
        announceSaved(id);
        await loadCollections();
    } catch (error) {
        update(id, (r) => { r.saveError = `Could not save. ${errorText(error)}`; });
    }
}

/** Close a tab, asking first if that would lose something. */
export function askClose(id: number) {
    const request = state.open.find((r) => r.id === id);
    if (!request) return;
    if (holdsWork(request)) openDialog({kind: 'close', ids: [id], name: nameOf(request)});
    else close(id);
}

export function askCloseOthers(id: number) {
    const unsaved = state.open.filter((r) => r.id !== id && holdsWork(r));
    if (unsaved.length) openDialog({kind: 'close', ids: unsaved.map((r) => r.id), name: nameOf(unsaved[0]), keep: id});
    else closeOthers(id);
}

/** The Save of the question asked before closing. A tab that cannot be saved stays open. */
export async function saveAndClose(id: number) {
    const request = state.open.find((r) => r.id === id);
    if (!request) return;
    if (!request.path) {
        openDialog({kind: 'save', id, name: nameOf(request), thenClose: true});
        return;
    }
    closeDialog();
    show(id); // where a failure is reported
    await save(id);
    const after = state.open.find((r) => r.id === id);
    if (after && !after.saveError && !isDirty(after)) close(id);
}

/**
 * After files are deleted: their tabs close, unless they hold changes, which
 * stay as requests that are not saved.
 */
export function forgetFiles(gone: (path: string) => boolean) {
    for (const request of state.open.filter((r) => r.path !== undefined && gone(r.path))) {
        if (isDirty(request)) {
            update(request.id, (r) => {
                r.path = undefined;
                r.snapshot = undefined;
                r.saveError = undefined;
            });
        } else {
            close(request.id);
        }
    }
}

/** Save a tab for the first time. */
export async function saveNew(id: number, name: string, folder: string) {
    const request = state.open.find((r) => r.id === id);
    if (!request) return;
    const written = snapshot(request);
    const saved = await CollectionService.Create(currentCollection(), folder, {...toFile(request), name});
    update(id, (r) => {
        r.name = saved.request.name;
        r.path = saved.path;
        r.snapshot = written;
        r.saveError = undefined;
    });
    announceSaved(id);
    await loadCollections();
}

/** A folder or collection was renamed: the tabs saved in it, or started in it, follow. */
export function retarget(from: string, to: string) {
    setState((s) => {
        for (const request of s.open) {
            if (request.path?.startsWith(`${from}/`)) request.path = to + request.path.slice(from.length);
            if (request.place === from || request.place?.startsWith(`${from}/`)) request.place = to + request.place.slice(from.length);
        }
    });
}

/** A saved request was moved, or renamed if `name` is given: its tab follows its file. */
export function followFile(path: string, to: string, name?: string) {
    setState((s) => {
        for (const request of s.open.filter((r) => r.path === path)) {
            if (name !== undefined) request.name = name;
            request.path = to;
        }
    });
}

/** Rename a tab that is not saved. */
export const renameTab = (id: number, name: string) => update(id, (r) => { r.name = name; });

/** Put one empty tab in place of all those open, stopping what they are sending. */
export function resetTabs() {
    for (const id of calls.keys()) cancel(id);
    setState((s) => {
        const request = newRequest();
        s.open.splice(0, s.open.length, request);
        s.activeId = request.id;
        s.runner = undefined;
    });
}

/** What an empty request writes to its file. */
export const emptyFile = () => toFile(newRequest());

/**
 * Put a request into a tab: the one asked for if nothing is in it, and else a
 * new one, started in `place`.
 */
export function fillOrOpen(id: number, filled: Partial<OpenRequest>, place: string | undefined) {
    setState((s) => {
        const asked = s.open.find((r) => r.id === id);
        // one from history is not empty, though nothing in it is unsaved
        if (asked && !asked.path && !asked.entry && !holdsWork(asked)) {
            Object.assign(asked, filled);
            return;
        }
        const request = {...newRequest(), ...filled, place};
        s.open.push(request);
        s.activeId = request.id;
        s.runner = undefined;
    });
}

/** Ask for a tab's new name. */
export function askRename(id: number) {
    const request = state.open.find((r) => r.id === id);
    if (request) openDialog({kind: 'rename', id, path: request.path, name: nameOf(request)});
}

export function close(id: number) {
    cancel(id);
    setState((s) => {
        const index = s.open.findIndex((r) => r.id === id);
        s.open.splice(index, 1);
        if (!s.open.length) s.open.push(newRequest());
        if (s.activeId === id) s.activeId = s.open[Math.min(index, s.open.length - 1)].id;
    });
}

/** Put the request tabs in the order of these ids, as the tab strip shows them (tabStrip.ts). */
export function orderTabs(ids: number[]) {
    setState((s) => {
        const ordered = ids.map((id) => s.open.find((r) => r.id === id)).filter((r) => r !== undefined);
        if (ordered.length === s.open.length) s.open.splice(0, s.open.length, ...ordered);
    });
}

/** Open an unsaved copy of a tab next to it. */
export function duplicate(id: number) {
    setState((s) => {
        const index = s.open.findIndex((r) => r.id === id);
        const original = s.open[index];
        if (!original) return;
        const copy: OpenRequest = {
            ...newRequest(),
            name: `${nameOf(original)} copy`,
            place: placeOf(original),
            method: original.method,
            url: original.url,
            params: original.params.map((row) => ({...row})),
            headers: original.headers.map((row) => ({...row})),
            body: original.body,
            bodyType: original.bodyType,
            rawFormat: original.rawFormat,
            form: original.form.map((row) => ({...row})),
            multipart: original.multipart.map((row) => ({...row})),
            file: original.file,
            auth: original.auth,
            token: original.token,
            pre: original.pre,
            tests: original.tests,
        };
        s.open.splice(index + 1, 0, copy);
        s.activeId = copy.id;
        s.runner = undefined;
    });
}

export function closeOthers(id: number) {
    for (const other of calls.keys()) {
        if (other !== id) cancel(other);
    }
    setState((s) => {
        const keep = s.open.find((r) => r.id === id);
        if (!keep) return;
        s.open.splice(0, s.open.length, keep);
        s.activeId = id;
        s.runner = undefined;
    });
}

/** A saved request as it stands: what its tab holds if it is open, and else its file. */
export const tabOrFile = (saved: Saved) => state.open.find((r) => r.path === saved.path) ?? opened(saved);

/**
 * A saved request as a run sends it: what its tab holds if it is open, so that
 * unsaved edits and a typed token are used, and else its file.
 */
export function forRun(saved: Saved) {
    const request = tabOrFile(saved);
    return {outgoing: toSend(request), file: toFile(request), bearer: request.auth === AuthType.Bearer, token: tokenOf(request), pre: request.pre, tests: request.tests};
}

/** Whose cookies a tab uses; one not saved yet belongs to the collection showing. */
export const collectionOf = (request: OpenRequest) => (request.path === undefined ? currentCollection() : requestPlace(request.path).collection);

/** Counts the sends that have ended: each may have changed the cookie jars, which only Go can see into. */
const [sendsEnded, setSendsEnded] = createSignal(0);
export {sendsEnded};

/** Send the active request. The answer goes to its tab, whichever is active by then. */
export async function send() {
    const request = active();
    if (request.sending) return;
    const id = request.id;
    const outgoing = toSend(request);
    const collection = collectionOf(request);
    // the scripts as they are now, whatever is typed while the request is out
    const scripts = {pre: request.pre, tests: request.tests};
    // as it is now, with its variables unfilled
    const sent = {at: Date.now(), request: toFile(request), token: tokenOf(request)};

    update(id, (r) => {
        r.sending = true;
        r.response = undefined;
        r.preResult = undefined;
        r.testResult = undefined;
        r.failure = undefined;
        r.note = SENDING_NOTE;
    });
    const call = RequestService.Send(collection, settings().environment, outgoing, scripts);
    calls.set(id, call);
    try {
        const answer = await call;
        const response = answer.response;
        if (!response.failure) announceAnswer(id);
        // a variable with no value, or a script that failed, stops a request before it goes
        if (response.failure?.kind !== FailureKind.FailureVariable && !answer.pre?.error) {
            record(collection, {...sent, status: response.status, duration: response.duration});
        }
        update(id, (r) => {
            r.sending = false;
            if (response.failure) r.failure = response.failure;
            else r.response = response;
            r.preResult = answer.pre ?? undefined;
            r.testResult = answer.tests ?? undefined;
        });
        // a script may have changed the environment's file
        if ([answer.pre, answer.tests].some((result) => result?.changes?.some((c) => c.scope === Scope.ScopeEnvironment))) {
            await refreshEnvironments();
        }
    } catch (error) {
        update(id, (r) => {
            r.sending = false;
            if (error instanceof CancelError) r.note = CANCELLED_NOTE;
            // refused before it was sent: a URL or a variable to put right
            else r.failure = {kind: FailureKind.FailureOther, title: NOT_SENT_TITLE, message: sentence(error), detail: '', attempts: 0};
        });
    } finally {
        calls.delete(id);
        setSendsEnded((n) => n + 1);
    }
}

/** The tab has been neither sent nor stopped. */
export const isUnsent = (request: OpenRequest) => !request.sending && !request.response && !request.failure && request.note === NOT_SENT_NOTE;

/** Stop a tab's request, if one is in flight. */
export function cancel(id: number) {
    calls.get(id)?.cancel();
}
