import {createSignal, Show} from "solid-js";
import type {ScreenshotProps} from "./Screenshot.types";

/** A picture of an extension at work, as wide as its place. One that cannot be loaded is left out. */
export function Screenshot(props: ScreenshotProps) {
    const [failed, setFailed] = createSignal(false);
    return (
        <Show when={!failed()}>
            <img src={props.src} alt={props.alt} class="block w-full rounded-md border border-border" onError={() => setFailed(true)}/>
        </Show>
    );
}
