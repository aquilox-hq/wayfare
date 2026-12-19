import {createEffect, For, Show} from "solid-js";
import {textLook} from "../../primitives/Text";
import {Floating} from "../Floating";
import {listRow} from "../ListRow";
import type {VariableListProps} from "./VariableList.types";

const GAP = 4; // between the field and the list
const ROW = 30; // an `option` row, to know whether the list fits under the field

// Fixed to the window, so that a table's frame or a scrolling panel cannot clip it.
function place(field: HTMLElement, rows: number) {
    const box = field.getBoundingClientRect();
    const above = box.bottom + GAP + rows * ROW > window.innerHeight;
    return {
        left: `${box.left}px`,
        top: above ? undefined : `${box.bottom + GAP}px`,
        bottom: above ? `${window.innerHeight - box.top + GAP}px` : undefined,
    };
}

/** The names suggested for the `{{variable}}` being typed. */
export function VariableList(props: VariableListProps) {
    // the field can move from under the list, which then closes
    createEffect(
        () => props.suggestions.open(),
        (open) => {
            if (!open) return;
            const close = () => props.suggestions.close();
            window.addEventListener('resize', close);
            document.addEventListener('wheel', close, true);
            return () => {
                window.removeEventListener('resize', close);
                document.removeEventListener('wheel', close, true);
            };
        },
    );

    return (
        <Show when={props.suggestions.open()}>
            <Floating id={props.suggestions.listId} role="listbox" aria-label="Variables" class="fixed min-w-48 max-w-96" style={place(props.field(), props.suggestions.matches().length)}>
                <For each={props.suggestions.matches()}>
                    {(name, index) => (
                        <button
                            type="button"
                            id={props.suggestions.optionId(index())}
                            role="option"
                            tabindex="-1"
                            aria-selected={index() === props.suggestions.chosen() ? 'true' : 'false'}
                            class={[listRow('option', 'selected'), textLook('code'), 'flex items-center']}
                            // the field keeps the focus
                            onMouseDown={(e) => e.preventDefault()}
                            onClick={() => props.suggestions.accept(name)}
                        >
                            <span class="truncate">{name}</span>
                        </button>
                    )}
                </For>
            </Floating>
        </Show>
    );
}
