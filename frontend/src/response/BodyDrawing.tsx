import {Show} from "solid-js";
import {Kind} from "../../bindings/wayfare/internal/core/bodytools";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {BodyPreview, HtmlPreview, Text} from "../design-system";
import {bodySource} from "./bodies";
import {isDrawn} from "./bodyView";

/** The body drawn, for Preview: an HTML page as read so far, or a picture or PDF from the copy the app keeps. */
export function BodyDrawing(props: {response: HttpResponse; html: string}) {
    return (
        <Show
            when={isDrawn(props.response)}
            fallback={<HtmlPreview html={props.html} url={props.response.url}/>}
        >
            <Show
                when={bodySource(props.response)}
                fallback={<Text as="p" tone="muted" class="p-3">This body was not kept, so it cannot be drawn.</Text>}
            >
                {(src) => <BodyPreview kind={props.response.kind === Kind.KindPDF ? 'pdf' : 'image'} src={src()}/>}
            </Show>
        </Show>
    );
}
