import {For, omit, onSettled, Show} from "solid-js";
import {splitParts, type UrlPart} from "../../../lib/url";
import {variableParts} from "../../../lib/variables";
import {partClass, unknownVariable} from "../UrlField/UrlField.styles";
import {Input} from "../Input";
import {createSuggestions, VariableList} from "../VariableList";
import type {VariableInputProps} from "./VariableInput.types";

/**
 * An Input that takes `{{variables}}`: typing `{{` lists them, and the chosen
 * one is previewed in grey. Each `{{name}}` is a chip, as in the URL, and one
 * not in `variables` is marked as a mistake. `cell` is the one inside a table, as for Input.
 */
export function VariableInput(props: VariableInputProps) {
    let box!: HTMLDivElement;
    let copy: HTMLDivElement | undefined; // not there while a token is hidden
    const input = () => box.querySelector('input')!;
    const rest = omit(props, 'value', 'variables', 'onInput', 'cell', 'endRoom');
    const suggestions = createSuggestions(input, () => props.variables, () => props.value);
    const follow = () => { if (copy) copy.scrollLeft = input().scrollLeft; };

    // A hidden token is not drawn: the copy would show what the dots hide.
    const drawn = () => props.type !== 'password';
    // the text either side of the grey preview, which pushes what follows it along
    const halves = () => splitParts(variableParts(props.value), suggestions.preview()?.at ?? props.value.length);
    const isUnknown = (part: UrlPart) => part.kind === 'variable' && !props.variables.includes(part.text.slice(2, -2).trim());
    const parts = (list: UrlPart[]) => (
        <For each={list} keyed={false}>{(part) => <span class={isUnknown(part()) ? unknownVariable : partClass[part().kind]}>{part().text}</span>}</For>
    );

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
            {/* a copy of the text under the see-through input, with its variables coloured and the grey preview */}
            <Show when={drawn()}>
                <div
                    ref={(el) => { copy = el; }}
                    // the field's padding, and for one that has an edge, its width and its ground
                    class={['pointer-events-none absolute inset-0 flex items-center overflow-hidden type-code whitespace-pre', props.cell ? 'px-2' : 'rounded-md border border-transparent bg-field px-3', {'pr-8': props.endRoom}]}
                    aria-hidden="true"
                >
                    {parts(halves()[0])}
                    <span class="text-faint">{suggestions.preview()?.ghost}</span>
                    {parts(halves()[1])}
                </div>
            </Show>
            <Input
                {...rest}
                cell={props.cell}
                seeThrough={drawn()}
                // It fills its box, so that a button laid over its end sits inside it.
                class={['w-full', {'pr-8': props.endRoom}]}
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
            <VariableList suggestions={suggestions} field={() => box}/>
        </div>
    );
}
