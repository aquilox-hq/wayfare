import {highlightCode} from "@lezer/highlight";
import {createMemo, For} from "solid-js";
import {parser} from "../CodeEditor/javascript";
import type {Piece, CodeProps} from "./Code.types";
import {colours} from "./Code.styles";

function pieces(code: string): Piece[] {
    const found: Piece[] = [];
    highlightCode(code, parser.parse(code), colours, (text, colour) => found.push({text, colour}), () => found.push({text: '\n', colour: ''}));
    return found;
}

/**
 * JavaScript that is only read, such as an example in a guide: coloured like
 * the script editor, and selectable. Inline in a line of text, or with `block`
 * in a box of its own. It is drawn as text nodes, never as HTML.
 */
export function Code(props: CodeProps) {
    const parts = createMemo(() => pieces(props.code));
    const content = (
        <For each={parts()} keyed={false}>
            {(part) => <span class={part().colour}>{part().text}</span>}
        </For>
    );
    return props.block
        ? <pre class="type-code overflow-x-auto rounded-md border border-border bg-field p-3 text-foreground select-text">{content}</pre>
        : <code class="type-code text-foreground select-text">{content}</code>;
}
