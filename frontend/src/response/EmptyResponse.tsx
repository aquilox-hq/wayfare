import {Show} from "solid-js";
import type {JSX} from "@solidjs/web";
import {Logo} from "../design-system";

/**
 * The icon with a message under it, the two together a little above the middle
 * of the room there is, where they look centred.
 */
export function EmptyResponse(props: {icon: boolean; class?: string; style?: JSX.CSSProperties; children: JSX.Element}) {
    return (
        <div class={['flex flex-1 flex-col items-center justify-center gap-4 px-3 pb-20', props.class]} style={props.style}>
            <Show when={props.icon}>
                <Logo faded/>
            </Show>
            <div class="max-w-full">{props.children}</div>
        </div>
    );
}
