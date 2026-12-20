import type {CountChipProps} from "./CountChip.types";
import {chip, plainLook, statusLooks} from "./CountChip.styles";

/**
 * A count in a small pill: a tab's Params or Headers, or the tests of a send,
 * tinted by how they went. Its colour is never alone: a tinted one says in words
 * what it stands for.
 */
export function CountChip(props: CountChipProps) {
    return (
        <span class={[chip, props.status ? statusLooks[props.status.variant] : plainLook]} title={props.status?.label}>
            {props.count}
            {props.status ? <span class="sr-only"> ({props.status.label})</span> : null}
        </span>
    );
}
