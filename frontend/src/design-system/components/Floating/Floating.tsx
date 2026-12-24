import {omit} from "solid-js";
import type {FloatingProps} from "./Floating.types";

/**
 * A raised box that opens over the screen under what opened it, such as the
 * command palette's list: `raised`, edged in `border-strong`, above everything
 * else, and growing in as it opens. A `badge` holds a line of text and an action,
 * with room at its sides. Its place, size and scrolling go on `class`.
 */
export function Floating(props: FloatingProps) {
    const rest = omit(props, 'class', 'badge', 'around');
    return <div {...rest} class={['z-overlay rounded-md border border-border-strong bg-raised', props.around ? 'motion-safe:animate-fade-around' : 'motion-safe:animate-pop', props.badge ? 'px-3 py-1' : 'p-1', props.class]}/>;
}
