import {omit} from "solid-js";
import type {FloatingProps} from "./Floating.types";

/**
 * A raised box that opens over the screen under what opened it, such as the
 * command palette's list: `raised`, edged in `border-strong`, above everything
 * else, and growing in as it opens. Its place, size and scrolling go on `class`.
 */
export function Floating(props: FloatingProps) {
    const rest = omit(props, 'class');
    return <div {...rest} class={['z-overlay rounded-md border border-border-strong bg-raised p-1 motion-safe:animate-pop', props.class]}/>;
}
