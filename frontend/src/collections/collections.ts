// The saved requests. Go keeps them on disk; this holds the last listing.
import {createSignal} from "solid-js";
import {CollectionService} from "../../bindings/wayfare/internal/services/collections";
import type {Library} from "../../bindings/wayfare/internal/store/storage";
import {settings} from "../settings/settings";
import {failedWith} from "../lib/errors";

const [library, show] = createSignal<Library>({dir: '', collections: [], requests: [], signIns: {}, problems: []});
const [libraryError, setError] = createSignal('');
/** True until the first listing has come back, or failed; later ones keep the last on screen. */
const [libraryLoading, setLoading] = createSignal(true);
export {library, libraryError, libraryLoading};

export const collectionNames = () => (library().collections ?? []).map((c) => c.name);

/** The collection the sidebar shows: the one picked, or else the first. */
export function currentCollection() {
    const names = collectionNames();
    return names.includes(settings().collection) ? settings().collection : names[0] ?? '';
}

export const foldersOf = (collection: string) => library().collections?.find((c) => c.name === collection)?.folders ?? [];

let asked = 0;

/** Lists the saved requests again. Listings can come back out of order, so only the newest asked for is shown. */
export async function loadCollections() {
    const ask = ++asked;
    try {
        const listing = await CollectionService.List();
        if (ask !== asked) return;
        // it is read each time the window gets the focus, mostly unchanged: then nothing is drawn again
        if (JSON.stringify(listing) !== JSON.stringify(library())) show(listing);
        setError('');
        setLoading(false);
    } catch (error) {
        if (ask !== asked) return;
        setError(failedWith('Saved requests could not be loaded.', error));
        setLoading(false);
    }
}
