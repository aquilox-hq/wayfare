import {createSignal, Match, Show, Switch} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import {Text} from "../../primitives/Text";
import type {BodyPreviewProps} from "./BodyPreview.types";

/**
 * A picture or a PDF from a response, drawn by the webview from the copy the
 * app keeps. A picture fits the pane, centred, at no more than its own size; a
 * PDF fills the pane, in the webview's own viewer. Go serves it with a policy
 * that runs nothing and loads nothing else.
 */
export function BodyPreview(props: BodyPreviewProps) {
    // the picture that failed, so that a new one is tried again
    const [failed, setFailed] = createSignal('');
    const [loaded, setLoaded] = createSignal('');

    return (
        <div class="relative flex size-full items-center justify-center overflow-auto bg-well p-3">
            <Switch>
                <Match when={failed() === props.src}>
                    <Text as="p" tone="muted" role="alert">Could not show this {props.kind === 'pdf' ? 'PDF' : 'image'}. Save it to open it in another app.</Text>
                </Match>
                <Match when={props.kind === 'image'}>
                    <img
                        class="max-h-full max-w-full object-contain"
                        src={props.src}
                        alt="The response"
                        onLoad={() => setLoaded(props.src)}
                        onError={() => setFailed(props.src)}
                    />
                </Match>
                <Match when={props.kind === 'pdf'}>
                    <iframe class="absolute inset-0 block size-full border-0" title="Response PDF" src={props.src} onLoad={() => setLoaded(props.src)}/>
                </Match>
            </Switch>
            <Show when={loaded() !== props.src && failed() !== props.src}>
                <div class="absolute inset-0 flex items-center justify-center gap-2 bg-well text-faint" role="status">
                    <Icon name={IconName.Spinner} class="animate-spin motion-reduce:animate-none"/>
                    Loading preview…
                </div>
            </Show>
        </div>
    );
}
