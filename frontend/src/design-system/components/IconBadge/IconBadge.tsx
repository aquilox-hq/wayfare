import type {IconBadgeProps} from "./IconBadge.types";
import {tones, sizes} from "./IconBadge.styles";

/**
 * An icon on a tinted tile: square for what a thing is, such as a setting (`sm`)
 * or a runner's folder (`md`); `round` for how something went, such as a run's
 * outcome (`md`) or a failed send (`lg`). The icon is its child.
 */
export function IconBadge(props: IconBadgeProps) {
    return (
        <span class={['flex flex-none items-center justify-center', sizes[props.size ?? 'sm'], props.round ? 'rounded-full' : 'rounded-md', tones[props.tone]]}>
            {props.children}
        </span>
    );
}
