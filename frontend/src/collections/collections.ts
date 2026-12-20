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

export async function loadCollections() {
    try {
        show(await CollectionService.List());
        setError('');
        setLoading(false);
    } catch (error) {
        setError(failedWith('Saved requests could not be loaded.', error));
        setLoading(false);
    }
}
