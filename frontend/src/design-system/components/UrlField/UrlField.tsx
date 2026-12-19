import {For, omit, onSettled} from "solid-js";
import {urlParts, type UrlPart} from "../../../lib/url";
import {MethodDropdown} from "../MethodDropdown";
import type {UrlFieldProps} from "./UrlField.types";
import {partClass, unknownVariable, text} from "./UrlField.styles";

/**
 * The method and the URL, read as one field (DESIGN.md, "Variables"). The input's
 * own text is transparent: a copy drawn under it, in step with its scrolling,
 * shows each `{{variable}}` as a chip, and one with no value underlined in `danger`.
 */
export function UrlField(props: UrlFieldProps) {
    let input!: HTMLInputElement;
    let highlight!: HTMLDivElement;
    const rest = omit(props, 'value', 'method', 'onMethod', 'known', 'class', 'onScroll');
    const follow = () => { highlight.scrollLeft = input.scrollLeft; };
    const isUnknown = (part: UrlPart) => part.kind === 'variable' && !props.known(part.text.slice(2, -2).trim());

    // The caret can move the input's scroll without a scroll event (arrow keys, Home).
    onSettled(() => {
        document.addEventListener('selectionchange', follow);
        return () => document.removeEventListener('selectionchange', follow);
    });

    return (
        <div class={['focus-field-group flex h-9 min-w-0 rounded-md border border-border-strong bg-field', props.class]}>
            <MethodDropdown joined value={props.method} onChange={props.onMethod} class="min-w-25 flex-none"/>
            <div class="relative min-w-0 flex-1">
                <div ref={highlight} class={['pointer-events-none absolute inset-0 overflow-hidden leading-(--size-bar)! whitespace-pre', text]} aria-hidden="true">
                    <For each={urlParts(props.value)} keyed={false}>{(part) => <span class={isUnknown(part()) ? unknownVariable : partClass[part().kind]}>{part().text}</span>}</For>
                </div>
                <input
                    autocomplete="off"
                    spellcheck="false"
                    {...rest}
                    ref={input}
                    class={['relative h-full w-full bg-transparent text-transparent caret-foreground outline-none placeholder:text-faint', text]}
                    value={props.value}
                    onScroll={follow}
                />
            </div>
        </div>
    );
}
