import {omit, onSettled} from "solid-js";
import {Input} from "../Input";
import {createSuggestions, VariableList} from "../VariableList";
import type {VariableInputProps} from "./VariableInput.types";

/**
 * A table cell's field that takes `{{variables}}`: typing `{{` lists them, and
 * the chosen one is previewed in grey.
 */
export function VariableInput(props: VariableInputProps) {
    let box!: HTMLDivElement;
    let copy!: HTMLDivElement;
    const input = () => box.querySelector('input')!;
    const rest = omit(props, 'value', 'variables', 'onInput');
    const suggestions = createSuggestions(input, () => props.variables, () => props.value);
    const follow = () => { copy.scrollLeft = input().scrollLeft; };

    // the text either side of the grey preview
    const before = () => props.value.slice(0, suggestions.preview()?.at);
    const after = () => props.value.slice(before().length);

    onSettled(() => {
        const moved = () => {
            if (document.activeElement !== input()) return;
            follow();
            suggestions.moved();
        };
        document.addEventListener('selectionchange', moved);
        return () => document.removeEventListener('selectionchange', moved);
    });

    return (
        <div ref={box} class="relative min-w-0 flex-1">
            <Input
                {...rest}
                cell
                // while there is a preview, the copy draws the text, so that what follows the caret makes room
                class={{'text-transparent caret-foreground': !!suggestions.preview()}}
                value={props.value}
                role="combobox"
                aria-autocomplete="list"
                aria-expanded={suggestions.open() ? 'true' : 'false'}
                aria-controls={suggestions.open() ? suggestions.listId : undefined}
                aria-activedescendant={suggestions.open() ? suggestions.optionId(suggestions.chosen()) : undefined}
                onInput={(e) => { suggestions.typed(); props.onInput(e); }}
                onKeyDown={suggestions.keyDown}
                onBlur={suggestions.close}
                onScroll={follow}
            />
            {/* a copy of the text, unseen until there is a preview to draw within it */}
            <div ref={copy} class="pointer-events-none absolute inset-0 flex items-center overflow-hidden px-2 type-code whitespace-pre" aria-hidden="true">
                <span class={{invisible: !suggestions.preview()}}>{before()}</span>
                <span class="text-faint">{suggestions.preview()?.ghost}</span>
                <span class={{invisible: !suggestions.preview()}}>{after()}</span>
            </div>
            <VariableList suggestions={suggestions} field={() => box}/>
        </div>
    );
}
