import {StatusDot} from "../StatusDot";
import type {StatusBadgeProps} from "./StatusBadge.types";
import {variants} from "./StatusBadge.styles";

/** A dot and a label, never one without the other. */
export function StatusBadge(props: StatusBadgeProps) {
    return (
        <span class={['inline-flex items-center gap-2 type-body-strong', variants[props.variant]]}>
            <StatusDot variant={props.variant} size="md"/>
            {props.label}
        </span>
    );
}
