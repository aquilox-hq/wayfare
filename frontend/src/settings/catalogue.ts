// The catalogue of extensions, which Go downloads when Extensions is first shown.
// It is kept until the app closes.
import {createSignal} from "solid-js";
import {ExtensionService} from "../../bindings/wayfare/internal/services/extensions";
import type {Listed} from "../../bindings/wayfare/internal/services/extensions";
import {failedWith} from "../lib/errors";

const [entries, setEntries] = createSignal<Listed[] | undefined>(undefined);
const [catalogueError, setCatalogueError] = createSignal('');
/** What the catalogue holds: undefined until it has come. */
export {entries, catalogueError};

let asked = false; // readable at once, unlike the signals

/** Read the catalogue, unless it was read already or is on its way. After a failure it is read again. */
export async function loadCatalogue() {
    if (asked) return;
    asked = true;
    setCatalogueError('');
    try {
        setEntries((await ExtensionService.Catalogue()) ?? []);
    } catch (error) {
        asked = false;
        setCatalogueError(failedWith('Could not load the list of extensions.', error));
    }
}
