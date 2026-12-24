import {createEffect, createSignal, createUniqueId} from "solid-js";
import {onEscape} from "../../escape";
import {completion, ghostText, matchingNames, typedName} from "../../../lib/variables";

/**
 * The variables suggested while `{{name` is typed in a text field, and the keys
 * that choose among them. The field calls `typed` when its text is edited,
 * `keyDown` before its own keys, `moved` when the caret may have, and `close`
 * when it loses focus.
 */
export function createSuggestions(field: () => HTMLInputElement, names: () => string[], value: () => string) {
    const id = createUniqueId();
    // where the typing is; the list belongs to this text alone, so it closes if another takes its place
    const [at, setAt] = createSignal<{text: string; caret: number; typed: string}>();
    const [chosen, setChosen] = createSignal(0);

    const matches = () => {
        const here = at();
        return here && here.text === value() ? matchingNames(names(), here.typed) : [];
    };
    const open = () => matches().length > 0;
    const close = () => { setAt(undefined); };

    createEffect(open, (isOpen) => (isOpen ? onEscape(close) : undefined));

    const accept = (name: string) => {
        const input = field();
        const {from, to, insert} = completion(input.value, input.selectionStart ?? input.value.length, name);
        input.setRangeText(insert, from, to, 'end');
        close();
        // the field's owner learns of the new text as it does of typing
        input.dispatchEvent(new Event('input', {bubbles: true}));
        // that event opens nothing: the caret is past the closing braces
    };

    return {
        matches,
        open,
        chosen,
        close,
        accept,
        listId: `variables-${id}`,
        optionId: (index: number) => `variable-${id}-${index}`,
        /** The grey text of the chosen name, and where in the text it goes. */
        preview(): {at: number; ghost: string} | undefined {
            const here = at();
            const name = matches()[chosen()];
            const ghost = here && name ? ghostText(here.text, here.caret, name) : '';
            return ghost ? {at: here!.caret, ghost} : undefined;
        },
        typed() {
            const {value: text, selectionStart: caret, selectionEnd} = field();
            const typed = caret === null || caret !== selectionEnd ? undefined : typedName(text, caret);
            setAt(typed === undefined ? undefined : {text, caret: caret!, typed});
            setChosen(0);
        },
        moved() {
            const here = at();
            const input = field();
            if (here && (input.selectionStart !== here.caret || input.selectionEnd !== here.caret)) close();
        },
        /** Handles a key of the open list, and says whether it did. */
        keyDown(event: KeyboardEvent): boolean {
            const count = matches().length;
            if (!count || event.isComposing || event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return false;
            if (event.key === 'ArrowDown') setChosen((chosen() + 1) % count);
            else if (event.key === 'ArrowUp') setChosen((chosen() + count - 1) % count);
            else if (event.key === 'Tab' || event.key === 'Enter') accept(matches()[chosen()]);
            else return false;
            event.preventDefault();
            event.stopPropagation();
            return true;
        },
    };
}

export type Suggestions = ReturnType<typeof createSuggestions>;
