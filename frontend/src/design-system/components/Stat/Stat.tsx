import {Show} from "solid-js";
import type {StatProps} from "./Stat.types";

/**
 * A figure with its name above it: a count, a time. `unit` follows the value in
 * smaller, muted type ("/ 15 passed"); `note` is a line under it.
 */
export function Stat(props: StatProps) {
    return (
        <div class={['flex min-w-0 flex-col', props.class]}>
            <span class="type-label text-faint">{props.label}</span>
            <span class={['truncate type-subtitle', {'font-mono font-medium': props.mono}]}>
                {props.value}
                <Show when={props.unit}>
                    <span class="type-small text-muted"> {props.unit}</span>
                </Show>
            </span>
            <Show when={props.note}>
                <span class="truncate type-small text-faint">{props.note}</span>
            </Show>
        </div>
    );
}
