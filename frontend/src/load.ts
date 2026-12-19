// Data asked of Go for whatever is showing, such as the history of the
// collection in the sidebar, kept up to date as that changes.
import {createEffect, createSignal} from "solid-js";
import {failedWith} from "./lib/errors";

/** The state of a load: unset before the first answer, or after an ask that failed. */
const NOTHING_SHOWN = Symbol('nothing shown');

/**
 * Asks Go with `ask` for `key()`, again whenever it changes, and again for the
 * same key whenever what `again` reads changes. An undefined key asks nothing
 * and keeps what was shown.
 *
 * `value` is the last answer (`empty` before one, and after a failure), `error`
 * says why the last ask failed, prefixed with `failure`, and `loading` is true
 * until an answer for the key showing has come. Asking again for the same key
 * keeps the answer on screen, so a refresh does not flash. Keys are compared
 * with ===, so a key whose `loading` is read is a string or a number.
 * `setError` shows another failure in the same place, such as a change that
 * could not be made, until the next answer.
 *
 * Call it in a component, or under createRoot.
 */
export function createLoad<K, T>(options: {
    key: () => K | undefined;
    ask: (key: K) => Promise<T>;
    empty: T;
    failure: string;
    again?: () => unknown;
}) {
    // seeded through a function: T may itself be one, which createSignal would run
    const [value, setValue] = createSignal<T>(() => options.empty);
    const [error, setError] = createSignal('');
    // the key whose answer, or error, is on screen
    const [shownFor, setShownFor] = createSignal<K | typeof NOTHING_SHOWN>(NOTHING_SHOWN);

    createEffect(
        () => [options.key(), options.again?.()] as const,
        ([key]) => {
            if (key === undefined) return;
            // Answers can come back out of order: one asked for a collection
            // switched away from may arrive after the next one's. The cleanup
            // runs when the key changes, so only the newest ask is shown.
            let stale = false;
            options.ask(key).then(
                (found) => {
                    if (stale) return;
                    setValue(() => found);
                    setError('');
                    setShownFor(() => key);
                },
                (failed: unknown) => {
                    if (stale) return;
                    setValue(() => options.empty);
                    setError(failedWith(options.failure, failed));
                    setShownFor(() => key);
                },
            );
            return () => { stale = true; };
        },
    );

    return {
        value,
        error,
        setError,
        // nothing is asked for an undefined key, so nothing is on its way
        loading: () => {
            const key = options.key();
            return key !== undefined && shownFor() !== key;
        },
    };
}
