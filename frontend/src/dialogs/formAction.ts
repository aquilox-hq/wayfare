import {createSignal} from "solid-js";
import {errorSentence} from "../lib/errors";

/**
 * What a dialog's form does when it is sent: busy while it runs, so that it is
 * not sent twice, and the error to show if it failed. On success the dialog
 * closes, so it stays busy.
 */
export function createFormAction() {
    const [error, setError] = createSignal('');
    const [busy, setBusy] = createSignal(false);
    const run = async (action: () => Promise<void>) => {
        if (busy()) return;
        setBusy(true);
        try {
            await action();
        } catch (failure) {
            setError(errorSentence(failure));
            setBusy(false);
        }
    };
    return {error, busy, run};
}
