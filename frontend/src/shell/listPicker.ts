// A list picked from while the focus stays in a field: the command palette, and the list of
// open tabs.
import {type Accessor, createEffect, createSignal, flush} from "solid-js";
import {onEscape} from "../design-system";

/**
 * Which option of such a list is highlighted, and what closes the list. `id` is the list's, from
 * which each option's is made; `count` is how many options there are now. While `open`, Escape
 * calls `onEscape`, and a press outside `root` calls `onOutside`. Call it in a component.
 */
export function createListPicker(options: {
    id: string;
    count: () => number;
    open: Accessor<boolean>;
    root: () => HTMLElement;
    onEscape: () => void;
    onOutside: () => void;
}) {
    const [picked, setPicked] = createSignal(0);
    // the list can shrink under the highlight
    const current = () => Math.min(picked(), options.count() - 1);
    const optionId = (index: number) => `${options.id}-${index}`;

    /** Bring the highlighted option into view. */
    const reveal = () => {
        flush(); // the highlight and the list must be on screen
        document.getElementById(optionId(current()))?.scrollIntoView({block: 'nearest'});
    };
    /** Move the highlight by `step`, around the ends. */
    const move = (step: number) => {
        const count = options.count();
        if (!count) return;
        setPicked((current() + step + count) % count);
        reveal();
    };

    // The list can be open without the focus in the field, so both close it wherever the focus is.
    createEffect(options.open, (isOpen) => {
        if (!isOpen) return;
        const outside = (e: Event) => { if (!options.root().contains(e.target as Node)) options.onOutside(); };
        const endEscape = onEscape(options.onEscape);
        document.addEventListener('pointerdown', outside, true);
        return () => {
            endEscape();
            document.removeEventListener('pointerdown', outside, true);
        };
    });

    return {current, setPicked, optionId, reveal, move};
}
