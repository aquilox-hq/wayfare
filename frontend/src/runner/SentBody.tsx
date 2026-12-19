import {createMemo, Show} from "solid-js";
import {CodeEditor} from "../design-system";
import {prettify} from "../lib/pretty";
import {sentRequest} from "./runner";
import {CONTENT_TYPE} from "../request/outgoing";

let docKeys = 0;

/**
 * The body a step of a run sends, laid out for its type and wrapped. It takes
 * the height left to it and scrolls down; with no body it shows nothing.
 */
export function SentBody(props: {id: number; index: number}) {
    const body = createMemo(() => {
        const request = sentRequest(props.id, props.index);
        const text = request?.body ?? '';
        if (!text.trim()) return undefined;
        const type = request?.headers?.find((h) => h.key.toLowerCase() === CONTENT_TYPE.toLowerCase())?.value ?? '';
        const pretty = prettify(text, type);
        return {text: pretty?.text ?? text, language: pretty?.language ?? 'text', key: ++docKeys};
    });
    return (
        <Show when={body()}>
            {(b) => (
                <div class="min-h-[96px] flex-1 overflow-y-auto rounded-md border border-border bg-field p-2">
                    <CodeEditor label="Request body" docKey={b().key} value={b().text} language={b().language} readOnly/>
                </div>
            )}
        </Show>
    );
}
