// Saved requests, folders and collections as files: made, renamed, moved, deleted, imported and exported,
// with the open tabs kept in step. The listing itself is in collections.ts.
import {CollectionService, type Format, type Transfer} from "../../bindings/wayfare/internal/services/collections";
import {currentCollection, library, loadCollections} from "./collections";
import {failed, openDialog} from "../dialogs/dialogs";
import {loadEnvironments} from "../environments/environments";
import {historyChanged} from "../history/history";
import {plural} from "../lib/format";
import {readPlace} from "../lib/savedPath";
import type {SignInValues} from "../request/request";
import {toSignIn} from "../request/saved";
import {changeSettings} from "../settings/settings";
import {followFile, retarget} from "../request/saving";
import {emptyFile, holdsWork, nameOf, openSaved, renameTab, resetTabs, state} from "../request/store";

// Go checks this too; checked here first so that a huge file is never read.
const MAX_IMPORT = 50 * 1024 * 1024;

/** Show another collection, with one empty tab in place of those open. */
export function showCollection(collection: string) {
    resetTabs();
    changeSettings({collection});
}

/** Switch collections, asking first if closing the tabs would lose something. */
export function switchCollection(collection: string) {
    if (collection === currentCollection()) return;
    const losing = state.open.filter(holdsWork);
    if (losing.length) openDialog({kind: 'close', ids: losing.map((r) => r.id), name: nameOf(losing[0]), switchTo: collection});
    else showCollection(collection);
}

// The tabs of what is deleted follow the listing read after it (request/reloading.ts).

export async function remove(path: string) {
    try {
        await CollectionService.Delete(path);
    } finally {
        await loadCollections(); // after a failure too, as some or all of it may be gone
    }
}

export async function removeFolder(folder: string) {
    try {
        await CollectionService.DeleteFolder(folder);
    } finally {
        await loadCollections(); // after a failure too, as some or all of it may be gone
    }
}

/** Set how a collection or a folder signs in. */
export async function setSignIn(path: string, values: SignInValues) {
    await CollectionService.SetSignIn(path, toSignIn(values));
    await loadCollections();
}

/** Rename a folder, and move the open tabs with it. Returns its new name. */
export async function renameFolder(folder: string, name: string) {
    const next = await CollectionService.RenameFolder(folder, name);
    retarget(folder, next);
    await loadCollections();
    return next;
}

/** Rename a saved request, and the tab showing it, or else a tab that is not saved. */
export async function rename(target: {id?: number; path?: string}, name: string) {
    const {id, path} = target;
    if (!path) {
        if (id !== undefined) renameTab(id, name);
        return undefined;
    }
    const saved = await CollectionService.Rename(path, name);
    followFile(path, saved.path, saved.request.name);
    await loadCollections();
    return saved.path;
}

/** Move a saved request to another folder, and its tab with it. Returns its new path. */
export async function move(path: string, folder: string) {
    const saved = await CollectionService.Move(path, folder);
    followFile(path, saved.path);
    await loadCollections();
    return saved.path;
}

/** Ask where a saved request should go. */
export function askMove(path: string) {
    const saved = library().requests?.find((r) => r.path === path);
    if (saved) openDialog({kind: 'move', path, name: saved.request.name, collection: saved.collection, folder: saved.folder});
}

/** Rename a collection, and move the open tabs with it. */
export async function renameCollection(collection: string, name: string) {
    const next = await CollectionService.RenameCollection(collection, name);
    retarget(collection, next);
    await loadCollections();
    changeSettings({collection: next});
}

export async function removeCollection(collection: string) {
    try {
        await CollectionService.DeleteCollection(collection);
    } finally {
        // after a failure too, as some or all of its files may be gone
        await loadCollections();
        historyChanged(); // one that stays, being the last, has the same name
    }
}

/** Write a collection to a file the user picks. False if none was chosen. Throws if it failed. */
export async function exportCollection(collection: string, format: Format) {
    const done = await CollectionService.Export(collection, format);
    if (!done.path) return false;
    const carried = done.environments?.length
        ? ` It holds ${plural(done.environments.length, 'environment')}, with every value but Secret ones.`
        : '';
    openDialog({
        kind: 'notice',
        title: 'Collection exported',
        message: `${plural(done.requests, 'request')} from “${done.collection}” written to ${done.path}.${carried} Typed tokens and passwords are not included.`,
        notes: done.notes ?? [],
    });
    return true;
}

/** Bring in a file picked in the system's dialog. False if none was chosen. Throws if it failed. */
export async function importFile(format: Format) {
    return imported(await CollectionService.Import(format));
}

/** Bring in a file dropped on the window. Throws if it failed. */
export async function importDropped(format: Format, file: File) {
    if (file.size > MAX_IMPORT) throw new Error('the file is larger than 50 MB');
    return imported(await CollectionService.ImportText(format, file.name, await file.text()));
}

/** Switch the sidebar to what was imported, and say what happened. */
async function imported(done: Transfer) {
    if (!done.path) return false;
    const environments = done.environments ?? [];
    if (environments.length) await loadEnvironments();
    // None is put to use: their addresses came from the file, so the user chooses.
    const named = environments.map((name) => `“${name}”`).join(', ');
    const check = environments.length ? ` Check ${environments.length === 1 ? 'the environment' : 'the environments'} ${named} before choosing one to send with.` : '';
    if (!done.collection) {
        openDialog({kind: 'notice', title: 'Environment imported', message: `Imported ${named}.${check}`, notes: done.notes ?? []});
        return true;
    }
    changeSettings({collection: currentCollection()}); // stay here while the list changes
    await loadCollections();
    // With tabs that would lose something, stay: switching is then asked about when it is picked.
    const stay = state.open.some(holdsWork);
    if (!stay) showCollection(done.collection);
    const staying = stay ? ' Pick it in the sidebar to open it; your open tabs are still here.' : '';
    openDialog({
        kind: 'notice',
        title: 'Collection imported',
        message: `${plural(done.requests, 'request')} imported into “${done.collection}”.${check}${staying}`,
        notes: done.notes ?? [],
    });
    return true;
}

/** Save an empty request in a folder, given as collection/folder, and open it. */
export async function newInFolder(path: string) {
    const {collection, folder} = readPlace(path);
    try {
        const saved = await CollectionService.Create(collection, folder, emptyFile());
        await loadCollections();
        openSaved(saved);
    } catch (error) {
        failed('New request failed')(error);
    }
}

/** Make a collection, and return its name. */
export async function createCollection(name: string) {
    const made = await CollectionService.CreateCollection(name);
    changeSettings({collection: currentCollection()}); // stay here while the list changes
    await loadCollections();
    return made;
}

export async function createFolder(collection: string, name: string) {
    await CollectionService.CreateFolder(collection, name);
    await loadCollections();
}
