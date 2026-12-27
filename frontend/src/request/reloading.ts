// The saved requests read again when the window gets the focus, as a git pull may
// have changed them, and the open tabs following their files. follow.ts has the
// rules. Imports store.ts, which never imports this back.
import {Events} from "@wailsio/runtime";
import {createEffect, createRoot, untrack} from "solid-js";
import type {Library, Saved} from "../../bindings/wayfare/internal/store/storage";
import {library, loadCollections} from "../collections/collections";
import {follow, Follow} from "./follow";
import type {OpenRequest} from "./request";
import {contentOf, fromFile, snapshot} from "./saved";
import {close, placeOf, state, update} from "./store";

const inLibrary = (listing: Library, path?: string) => listing.requests?.find((saved) => saved.path === path);

/** Put what a file holds in its tab. */
function take(tab: OpenRequest, saved: Saved) {
    const next = fromFile(saved.request);
    update(tab.id, (r) => {
        Object.assign(r, next);
        r.snapshot = snapshot(next);
        r.onDisk = contentOf(saved.request);
        r.secretLocked = saved.secretLocked;
        r.fileChanged = false;
        r.saveError = undefined;
    });
}

function followListing(tab: OpenRequest, listing: Library) {
    const saved = inLibrary(listing, tab.path);
    const next = follow(tab, saved?.request, listing.problems ?? []);
    if (next === Follow.Close) {
        close(tab.id);
        return;
    }
    if (next === Follow.Unsave) {
        const place = placeOf(tab);
        update(tab.id, (r) => {
            r.path = undefined;
            r.place = place;
            r.snapshot = undefined;
            r.onDisk = undefined;
            r.fileChanged = false;
            r.saveError = undefined;
        });
        return;
    }
    if (!saved) return; // it cannot be read just now
    if (next === Follow.Take) {
        take(tab, saved);
        return;
    }
    update(tab.id, (r) => {
        r.fileChanged = next === Follow.Wait;
        r.name = saved.request.name; // a saved tab's name is its file's, never an edit
    });
}

/** Put what its file holds now in a tab, in place of the changes made there. */
export function loadChanges(id: number) {
    const tab = state.open.find((r) => r.id === id);
    const saved = inLibrary(library(), tab?.path);
    if (tab && saved) take(tab, saved);
}

createRoot(() => createEffect(
    () => library(),
    // untracked: the tabs are looked at once for each listing, not each time they change
    (listing) => untrack(() => {
        for (const tab of state.open.filter((r) => r.path !== undefined)) followListing(tab, listing);
    }),
));

// the window's own event: the page's also comes when the focus leaves the HTML preview
Events.On(Events.Types.Common.WindowFocus, () => { void loadCollections(); });
