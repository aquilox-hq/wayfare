// Which saved requests are open, kept on disk as that changes, and opened again when
// the app starts. What is not saved is never kept.
// session.ts has the rules. Imports store.ts, which never imports this back.
import {createEffect, createRoot, createSignal, flush} from "solid-js";
import {SessionService} from "../../bindings/wayfare/internal/services/session";
import type {Session, Tab} from "../../bindings/wayfare/internal/store/session";
import {library, libraryError, libraryLoading} from "../collections/collections";
import {failed} from "../dialogs/dialogs";
import {cannotRead} from "./follow";
import {reopened, stillWaiting} from "./session";
import {restoreTabs, state} from "./store";

const KEEP_EVERY = 1000; // ms, at most

// The newest tabs not written yet; undefined once they are.
let waiting: Session | undefined;
let timer: number | undefined;
let writing: Promise<void> | undefined;

// Tabs with nothing to show, as their files could not be read at the start. They
// stay among those kept, to open the next time the app starts.
let unread: Tab[] = [];

/** Whether the open tabs are not on disk yet. */
const [unkept, setUnkept] = createSignal(false);
/** Whether the last write failed, so that the tabs would not open again. */
const [keepingFailed, setKeepingFailed] = createSignal(false);
export {unkept, keepingFailed};

async function writeWaiting() {
    while (waiting) {
        const session = waiting;
        waiting = undefined;
        try {
            await SessionService.Save(session);
            setKeepingFailed(false);
        } catch {
            // Said when it matters, as the app is about to quit (shell/leaving.ts).
            setKeepingFailed(true);
            if (!waiting) {
                // it still waits: the next change tries again, and so does quitting
                waiting = session;
                return;
            }
        }
    }
    setUnkept(false);
}

/** Write what is not on disk yet, now. */
export async function keepNow() {
    flush(); // so that the last change is among what is waiting
    clearTimeout(timer);
    timer = undefined;
    // one write at a time, or an older one could end last
    writing ??= writeWaiting().finally(() => { writing = undefined; });
    await writing;
}

function keepSoon({tabs, active}: {tabs: Tab[]; active: number}) {
    unread = stillWaiting(unread, tabs);
    waiting = {tabs: [...tabs, ...unread], active};
    setUnkept(true);
    timer ??= setTimeout(() => void keepNow(), KEEP_EVERY);
}

/** Keep the tabs from now on, each time that one is opened, closed, moved or shown. */
function startKeeping() {
    createRoot(() => createEffect(() => {
        const saved = state.open.flatMap(({id, path}) => (path ? [{id, path}] : []));
        return {tabs: saved.map(({path}) => ({path})), active: saved.findIndex(({id}) => id === state.activeId)};
    }, keepSoon));
}

/** Open the saved requests that were open when the app last closed, and keep the tabs from then on. */
async function openKept() {
    try {
        const session = await SessionService.Load();
        const {requests, problems} = library();
        const unreadable = (path: string) => libraryError() !== '' || cannotRead(path, problems ?? []);
        const last = reopened(session, requests ?? [], unreadable);
        unread = last.unread;
        restoreTabs(last.open, last.active);
    } catch (error) {
        failed('Could not reopen your tabs')(error);
    }
    startKeeping();
}

let started = false;

/** Open the kept tabs once the saved requests are listed, as most tabs are read from them. */
export function openSession() {
    createRoot(() => createEffect(libraryLoading, (loading) => {
        if (loading || started) return;
        started = true;
        void openKept();
    }));
}
