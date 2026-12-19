import {omit} from "solid-js";
import type {BarButtonProps} from "./BarButton.types";

/**
 * A button in the status bar: its words or icon in the bar's own type and colour,
 * brighter under the pointer. `warning` is a state to put right, such as TLS
 * certificates not verified, in `warning` at all times. Its size and layout go on
 * `class`.
 */
export function BarButton(props: BarButtonProps) {
    const rest = omit(props, 'warning', 'class');
    return (
        <button
            type="button"
            {...rest}
            class={['focus-ring rounded-sm', props.warning ? 'text-warning' : 'hover:text-foreground', props.class]}
        />
    );
}
