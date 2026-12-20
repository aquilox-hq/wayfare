// Saved requests, folders and collections as files: made, renamed, moved, deleted, imported and exported,
// with the open tabs kept in step. The listing itself is in collections.ts.
import {CollectionService} from "../../bindings/wayfare/internal/services/collections";
import {currentCollection, library, loadCollections} from "./collections";
import {failed, openDialog} from "../dialogs/dialogs";
import {historyChanged} from "../history/history";
import {plural} from "../lib/format";
import {readPlace} from "../lib/savedPath";
import type {SignInValues} from "../request/request";
import {toSignIn} from "../request/saved";
import {changeSettings} from "../settings/settings";
import {followFile, forgetFiles, retarget} from "../request/saving";
import {emptyFile, holdsWork, nameOf, openSaved, renameTab, resetTabs, state} from "../request/store";

/** Show another collection, with one empty tab in place of those open. */
export function showCollection(collection: string) {
    resetTabs();
    changeSettings({collection});
}

/** Switch collections, asking first if closing the tabs would lose something. */
export function switchCollection(collection: string) {
    if (collection === currentCollection()) return;
    const unsaved = state.open.filter(holdsWork);
    if (unsaved.length) openDialog({kind: 'close', ids: unsaved.map((r) => r.id), name: nameOf(unsaved[0]), switchTo: collection});
    else showCollection(collection);
}

export async function remove(path: string) {
    await CollectionService.Delete(path);
    forgetFiles((p) => p === path);
    await loadCollections();
}

export async function removeFolder(folder: string) {
    await CollectionService.DeleteFolder(folder);
    forgetFiles((p) => p.startsWith(`${folder}/`));
    await loadCollections();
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
    await CollectionService.DeleteCollection(collection);
    forgetFiles((p) => p.startsWith(`${collection}/`));
    await loadCollections();
    historyChanged(); // one that stays, being the last, has the same name
}

export async function exportCollection(collection: string) {
    try {
        const done = await CollectionService.Export(collection);
        if (!done.collection) return; // no file was chosen
        openDialog({
            kind: 'notice',
            title: 'Collection exported',
            message: `${plural(done.requests, 'request')} from “${done.collection}” written to ${done.path}. Tokens are not included.`,
            notes: done.notes ?? [],
        });
    } catch (error) {
        failed('Export failed')(error);
    }
}

/** Bring in a Postman collection and switch the sidebar to it. */
export async function importCollection() {
    try {
        const done = await CollectionService.Import();
        if (!done.collection) return;
        changeSettings({collection: currentCollection()}); // stay here while the list changes
        await loadCollections();
        // With unsaved tabs, stay: switching is then asked about when it is picked.
        const stay = state.open.some(holdsWork);
        if (!stay) showCollection(done.collection);
        const staying = stay ? ' Pick it in the sidebar to open it; your unsaved tabs are still here.' : '';
        openDialog({
            kind: 'notice',
            title: 'Collection imported',
            message: `${plural(done.requests, 'request')} imported into “${done.collection}”.${staying}`,
            notes: done.notes ?? [],
        });
    } catch (error) {
        failed('Import failed')(error);
    }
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
