// Writing tabs to their files, the questions asked before closing one that holds
// work, and keeping tabs in step with files that are deleted, moved or renamed.
// Imports store.ts, which never imports this back.
import {createSignal, flush} from "solid-js";
import {CollectionService} from "../../bindings/wayfare/internal/services/collections";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import {currentCollection, loadCollections} from "../collections/collections";
import type {OpenRequest} from "./request";
import {closeDialog, openDialog} from "../dialogs/dialogs";
import {failedWith} from "../lib/errors";
import {contentOf, snapshot, toFile} from "./saved";
import {active, close, closeOthers, holdsWork, isDirty, nameOf, openEntry, show, state, update} from "./store";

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

/** Whether a tab's file holds something other than what the tab last took from it or wrote. */
async function changedOnDisk(request: OpenRequest) {
    const listing = await CollectionService.List();
    const saved = listing.requests?.find((r) => r.path === request.path);
    return saved !== undefined && contentOf(saved.request) !== request.onDisk;
}

/**
 * Write a tab to its file, or ask for a name if it has none. A file changed
 * outside the app is not written over until the user has been told: the first
 * save says so, and the next one replaces it.
 */
export async function save(id: number = active().id) {
    const request = state.open.find((r) => r.id === id);
    if (!request) return;
    if (!request.path) {
        openDialog({kind: 'save', id, name: nameOf(request)});
        return;
    }
    try {
        if (!request.fileChanged && await changedOnDisk(request)) {
            update(id, (r) => { r.fileChanged = true; });
            await loadCollections();
            return;
        }
        // taken after the wait, with what was typed during it
        const written = snapshot(request);
        const saved = await CollectionService.Update(request.path, toFile(request));
        update(id, (r) => {
            r.snapshot = written;
            r.onDisk = contentOf(saved.request);
            r.fileChanged = false;
            r.saveError = undefined;
        });
        announceSaved(id);
        await loadCollections();
    } catch (error) {
        update(id, (r) => { r.saveError = failedWith('Could not save.', error); });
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
                r.onDisk = undefined;
                r.fileChanged = false;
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
        r.onDisk = contentOf(saved.request);
        r.saveError = undefined;
    });
    announceSaved(id);
    await loadCollections();
}

/** A folder or collection was renamed: the tabs saved in it, or started in it, follow. */
export function retarget(from: string, to: string) {
    for (const {id} of state.open) {
        update(id, (r) => {
            if (r.path?.startsWith(`${from}/`)) r.path = to + r.path.slice(from.length);
            if (r.place === from || r.place?.startsWith(`${from}/`)) r.place = to + r.place.slice(from.length);
        });
    }
}

/** A saved request was moved, or renamed if `name` is given: its tab follows its file. */
export function followFile(path: string, to: string, name?: string) {
    for (const {id} of state.open.filter((r) => r.path === path)) {
        update(id, (r) => {
            if (name !== undefined) r.name = name;
            r.path = to;
        });
    }
}

/** Open a history entry and ask what to save it as. */
export function saveEntry(entry: Entry) {
    openEntry(entry);
    flush(); // the tab must be there to be named
    void save();
}
