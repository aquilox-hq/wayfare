import {CancelError, type CancellablePromise} from "@wailsio/runtime";
import {createMemo, createRoot, createSignal, createStore} from "solid-js";
import type {Sent} from "../../bindings/wayfare/internal/core/sending";
import {RequestService} from "../../bindings/wayfare/internal/services/requests";
import {Scope} from "../../bindings/wayfare/internal/core/script";
import {FailureKind} from "../../bindings/wayfare/internal/core/engine";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";
import {currentCollection, foldersOf} from "../collections/collections";
import {Method} from "../lib/method";
import {openDialog} from "../dialogs/dialogs";
import {refreshEnvironments} from "../environments/environments";
import {record} from "../history/history";
import {errorSentence} from "../lib/errors";
import {withBlank} from "../lib/rows";
import {placeText, readPlace, requestPlace, type Place} from "../lib/savedPath";
import {hasQuery, urlName} from "../lib/url";
import {asWritten, sendOptions, stoppedBeforeSending, toSend} from "./outgoing";
import {typedSecret} from "./follow";
import {effective} from "./inherit";
import {AuthType, BodyType, RawFormat, type OpenRequest} from "./request";
import {contentOf, fromFile, snapshot, toFile, noSignIn, signInValues} from "./saved";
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
        ...noSignIn(),
        pre: '',
        tests: '',
        sending: false,
        note: NOT_SENT_NOTE,
    };
}

function opened(saved: Saved): OpenRequest {
    const request = {...newRequest(), ...fromFile(saved.request), path: saved.path};
    return {...request, snapshot: snapshot(request), onDisk: contentOf(saved.request)};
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
    const request = {...newRequest(), ...fromFile(entry.request), name: NEW_NAME};
    return {...request, snapshot: snapshot(request), entry: entryKey(entry)};
}

/** Nothing in the tab would be missed if another request took its place. */
const isSpare = (request: OpenRequest) => !request.path && !losesByClosing(request) && !request.sending && !request.response && !request.failure;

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

/** The tab holds changes that its file does not. */
export const isDirty = (request: OpenRequest) => request.path !== undefined && snapshot(request) !== request.snapshot;

/** The tab holds work that is not saved. */
export const holdsWork = (request: OpenRequest) => (request.path ? isDirty(request) : snapshot(request) !== (request.snapshot ?? untouched));

/** Closing the tab would lose something: unsaved work, or a typed secret, which no file holds. */
export const losesByClosing = (request: OpenRequest) => holdsWork(request) || typedSecret(request) !== undefined;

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

/**
 * Open the saved requests of the last time the app was open, and show the one at `active`.
 * What the user has opened or begun meanwhile stays, and stays shown.
 */
export function restoreTabs(saved: Saved[], active: number) {
    if (!saved.length) return;
    setState((s) => {
        const begun = s.open.filter((request) => !isSpare(request));
        // one the user has already opened again keeps its tab
        const restored = saved.map((one) => begun.find((request) => request.path === one.path) ?? opened(one));
        s.open.splice(0, s.open.length, ...restored, ...begun.filter((request) => !restored.includes(request)));
        // the tab that was shown may have been an empty one, which is gone
        if (!s.open.some((request) => request.id === s.activeId)) s.activeId = (restored[active] ?? restored[0]).id;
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
            ...signInValues(original),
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
    return {outgoing: toSend(request), written: asWritten(request), file: toFile(effective(request)), inherits: request.auth === AuthType.Inherit};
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
    // as it is now, with its variables unfilled
    const sent = {at: Date.now(), request: toFile(effective(request))};

    update(id, (r) => {
        r.sending = true;
        r.response = undefined;
        r.preResult = undefined;
        r.testResult = undefined;
        r.failure = undefined;
        r.note = SENDING_NOTE;
    });
    const call = RequestService.Send(collection, settings().environment, outgoing, sendOptions());
    calls.set(id, call);
    try {
        const answer = await call;
        const response = answer.response;
        if (!response.failure) announceAnswer(id);
        // a variable with no value, or a script that failed, stops a request before it goes
        if (!stoppedBeforeSending(response.failure) && !answer.pre?.error) {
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
            else r.failure = {kind: FailureKind.FailureOther, title: NOT_SENT_TITLE, message: errorSentence(error), detail: '', attempts: 0};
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
