import {For, omit, onSettled} from "solid-js";
import {splitParts, urlParts, type UrlPart} from "../../../lib/url";
import {MethodDropdown} from "../MethodDropdown";
import {createSuggestions, VariableList} from "../VariableList";
import type {UrlFieldProps} from "./UrlField.types";
import {partClass, unknownVariable, preview, text} from "./UrlField.styles";

/**
 * The method and the URL, read as one field (DESIGN.md, "Variables"). The input's
 * own text is transparent: a copy drawn under it, in step with its scrolling,
 * shows each `{{variable}}` as a chip, and one with no value underlined in `danger`.
 * Typing `{{` lists the variables, and the chosen one is previewed in grey.
 */
export function UrlField(props: UrlFieldProps) {
    let input!: HTMLInputElement;
    let highlight!: HTMLDivElement;
    const rest = omit(props, 'value', 'method', 'onMethod', 'known', 'variables', 'class', 'onScroll', 'onInput', 'onKeyDown');
    const follow = () => { highlight.scrollLeft = input.scrollLeft; };
    const isUnknown = (part: UrlPart) => part.kind === 'variable' && !props.known(part.text.slice(2, -2).trim());

    const suggestions = createSuggestions(() => input, () => props.variables, () => props.value);

    // the text either side of the grey preview, which pushes what follows it along
    const drawn = () => splitParts(urlParts(props.value), suggestions.preview()?.at ?? props.value.length);
    const parts = (list: UrlPart[]) => (
        <For each={list} keyed={false}>{(part) => <span class={isUnknown(part()) ? unknownVariable : partClass[part().kind]}>{part().text}</span>}</For>
    );

    // The caret can move the input's scroll without a scroll event (arrow keys, Home).
    onSettled(() => {
        const moved = () => { follow(); suggestions.moved(); };
        document.addEventListener('selectionchange', moved);
        return () => document.removeEventListener('selectionchange', moved);
    });

    return (
        <div class={['focus-field-group flex h-9 min-w-0 rounded-md border border-border-strong bg-field', props.class]}>
            <MethodDropdown joined value={props.method} onChange={props.onMethod} class="min-w-25 flex-none"/>
            <div class="relative min-w-0 flex-1">
                <div ref={highlight} class={['pointer-events-none absolute inset-0 overflow-hidden leading-(--size-bar)! whitespace-pre', text]} aria-hidden="true">
                    {parts(drawn()[0])}
                    <span class={preview}>{suggestions.preview()?.ghost}</span>
                    {parts(drawn()[1])}
                </div>
                <input
                    autocomplete="off"
                    spellcheck="false"
                    {...rest}
                    ref={input}
                    class={['relative h-full w-full bg-transparent text-transparent caret-foreground outline-none placeholder:text-faint', text]}
                    value={props.value}
                    onScroll={follow}
                    role="combobox"
                    aria-autocomplete="list"
                    aria-expanded={suggestions.open() ? 'true' : 'false'}
                    aria-controls={suggestions.open() ? suggestions.listId : undefined}
                    aria-activedescendant={suggestions.open() ? suggestions.optionId(suggestions.chosen()) : undefined}
                    onInput={(e) => { suggestions.typed(); props.onInput(e); }}
                    onKeyDown={(e) => { if (!suggestions.keyDown(e)) props.onKeyDown?.(e); }}
                    onBlur={suggestions.close}
                />
                <VariableList suggestions={suggestions} field={() => input}/>
            </div>
        </div>
    );
}
