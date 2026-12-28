import {omit} from "solid-js";
import type {BarButtonProps} from "./BarButton.types";

/**
 * A button in the status bar: its words or icon in the bar's own type and colour,
 * brighter under the pointer. `warning` is a state to put right, such as TLS
 * certificates not verified, in `warning` at all times. `accent` is news to act on,
 * filled with the accent. Its size and layout go on `class`.
 */
export function BarButton(props: BarButtonProps) {
    const rest = omit(props, 'warning', 'accent', 'class');
    const look = () => {
        if (props.accent) return 'bg-accent px-2 text-accent-ink hover:brightness-110';
        return props.warning ? 'text-warning' : 'hover:text-foreground';
    };
    return (
        <button
            type="button"
            {...rest}
            class={['focus-ring rounded-sm', look(), props.class]}
        />
    );
}
