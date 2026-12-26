// The catalogue of extensions, which Go downloads as Extensions is shown. What the server has
// is what is offered, so it is read again once it is a few minutes old: an extension can be
// added or taken out while the app is open. The last list shows until the new one comes.
import {createSignal} from "solid-js";
import {ExtensionService} from "../../bindings/wayfare/internal/services/extensions";
import type {Listed} from "../../bindings/wayfare/internal/services/extensions";
import {failedWith} from "../lib/errors";

const [entries, setEntries] = createSignal<Listed[] | undefined>(undefined);
const [catalogueError, setCatalogueError] = createSignal('');
/** What the catalogue holds: undefined until it has come. */
export {entries, catalogueError};

// As long as GitHub keeps a copy itself. In development the catalogue is a folder being worked
// on, so no copy of it is kept.
const KEPT_FOR = import.meta.env.DEV ? 0 : 5 * 60 * 1000;

let readAt = 0; // when it was last read, or 0 to read it next time
let loading = false; // readable at once, unlike the signals

/** The catalogue is no longer what the server has, so it is read the next time it is asked for. */
export function outdateCatalogue() {
    readAt = 0;
}

/** Read the catalogue, unless it is on its way or was read a moment ago. */
export async function loadCatalogue() {
    if (loading || Date.now() - readAt < KEPT_FOR) return;
    loading = true;
    setCatalogueError('');
    try {
        setEntries((await ExtensionService.Catalogue()) ?? []);
        readAt = Date.now();
    } catch (error) {
        setCatalogueError(failedWith('Could not load the list of extensions.', error));
    } finally {
        loading = false;
    }
}
