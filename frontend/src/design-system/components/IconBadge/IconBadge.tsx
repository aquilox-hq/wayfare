import {createSignal, Show} from "solid-js";
import type {IconBadgeProps} from "./IconBadge.types";
import {tones, sizes} from "./IconBadge.styles";

/**
 * An icon on a tinted tile: square for what a thing is, such as a runner's folder
 * (`md`); `round` for how something went, such as a run's
 * outcome (`md`) or a failed send (`lg`). The icon is its child, which a `picture`
 * covers: a thing's own icon, such as an extension's.
 */
export function IconBadge(props: IconBadgeProps) {
    // the address of the picture that could not be loaded, whose place the icon keeps
    const [failed, setFailed] = createSignal('');
    return (
        <span class={['flex flex-none items-center justify-center overflow-hidden', sizes[props.size], props.round ? 'rounded-full' : 'rounded-md', props.picture && failed() !== props.picture ? '' : tones[props.tone]]}>
            <Show when={props.picture && failed() !== props.picture} fallback={props.children}>
                <img src={props.picture} alt="" class="size-full object-contain" onError={() => setFailed(props.picture!)}/>
            </Show>
        </span>
    );
}
