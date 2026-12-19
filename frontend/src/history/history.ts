// What has been sent from the collection that is showing. Go keeps it on disk.
import {createRoot, createSignal} from "solid-js";
import {HistoryService} from "../../bindings/wayfare/internal/services/history";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import {currentCollection} from "../collections/collections";
import {errorText} from "../lib/errors";
import {createLoad} from "../load";

/** Counts the times what is on disk has changed. */
const [changes, setChanges] = createSignal(0);

const history = createRoot(() => createLoad({
    key: currentCollection,
    ask: async (collection: string) => (collection ? await HistoryService.List(collection) ?? [] : []),
    empty: [] as Entry[],
    failure: 'History could not be loaded.',
    again: changes,
}));

export const entries = history.value;
export const historyError = history.error;
/** Whether the showing collection's history is still on its way. A refresh of the same one keeps it on screen. */
export const historyLoading = history.loading;

export const historyChanged = () => setChanges((n) => n + 1);

// shown under the list, as historyError; dialogs.ts's failed opens a notice instead
const showError = (what: string) => (error: unknown) => history.setError(`${what} ${errorText(error)}`);

export function record(collection: string, entry: Omit<Entry, 'id' | 'bodyLeftOut'>) {
    if (!collection) return;
    void HistoryService.Add(collection, {...entry, id: 0, bodyLeftOut: false})
        .then(historyChanged, showError('Could not record the request.'));
}

export function deleteEntry(id: number) {
    void HistoryService.Delete(currentCollection(), id).then(historyChanged, showError('Could not delete.'));
}

/** Throws if it cannot, for the dialog that asks to say so. */
export async function clearHistory(collection: string) {
    await HistoryService.Clear(collection);
    historyChanged();
}
