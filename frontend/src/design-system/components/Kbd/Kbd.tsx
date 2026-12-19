import {omit} from "solid-js";
import type {KbdProps} from "./Kbd.types";

/**
 * One key of a shortcut, as a key cap: in the shortcut list, and at the end
 * of the top bar's search field. Its place and padding go on `class`.
 */
export function Kbd(props: KbdProps) {
    const rest = omit(props, 'class');
    return <kbd {...rest} class={['rounded-sm border border-border px-1 type-code-sm leading-4 text-muted', props.class]}/>;
}
