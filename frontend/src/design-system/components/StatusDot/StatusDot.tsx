import type {StatusDotProps} from "./StatusDot.types";
import {variants, sizes} from "./StatusDot.styles";

/**
 * A small round indicator in a status colour. `glow` adds a soft halo of the
 * same colour, only for what needs attention at once, such as a failure.
 * Colour alone says nothing: give it a `label` when no text beside it says the
 * same, and it is announced as an image; without one it is hidden from screen
 * readers.
 */
export function StatusDot(props: StatusDotProps) {
    return (
        // biome-ignore lint/a11y/useAriaPropsSupportedByRole: the role is img whenever there is a label
        <span
            class={['flex-none rounded-full', sizes[props.size ?? 'sm'], variants[props.variant], {'opacity-40': props.dim, 'shadow-[0_0_6px_currentColor]': props.glow}]}
            role={props.label ? 'img' : undefined}
            aria-label={props.label}
            aria-hidden={props.label ? undefined : 'true'}
            title={props.label}
        />
    );
}
