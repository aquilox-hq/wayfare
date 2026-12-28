import type {PillProps} from "./Pill.types";
import {sizes, variants} from "./Pill.styles";

/**
 * A small rounded label beside a name: "Active" on the environment in use, or
 * "sets post_id" on a request. `mono` is for a name a developer would copy.
 */
export function Pill(props: PillProps) {
    const look = () => [
        'inline-flex flex-none items-center gap-1 whitespace-nowrap rounded-full',
        sizes[props.dense ? 'dense' : props.mono ? 'mono' : 'normal'],
        variants[props.variant ?? 'muted'],
        props.class,
    ];
    return props.onClick
        ? <button type="button" class={['focus-ring', look()]} title={props.title} aria-label={props.label} onClick={() => props.onClick?.()}>{props.children}</button>
        : <span class={look()} title={props.title}>{props.children}</span>;
}
