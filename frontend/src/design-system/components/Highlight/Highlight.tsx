import {omit} from "solid-js";
import type {HighlightProps} from "./Highlight.types";

/**
 * A row that can be pointed at, such as a setting when Settings opens at it:
 * it blinks twice in an accent tint, then stays on `selected` (DESIGN.md, "Motion").
 */
export function Highlight(props: HighlightProps) {
    const rest = omit(props, 'on', 'class');
    return <div {...rest} class={['rounded-md', {'bg-selected motion-safe:animate-blink': props.on}, props.class]}/>;
}
