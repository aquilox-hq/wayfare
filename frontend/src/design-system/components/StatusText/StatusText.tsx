import {statusText} from "../../tokens/status";
import {StatusIcon} from "../StatusIcon";
import type {StatusTextProps} from "./StatusText.types";

/** A result in words, after its check or cross, both in the variant's colour: "3 passed". `small` is in `type-small`. */
export function StatusText(props: StatusTextProps) {
    return (
        <span class={['inline-flex items-center gap-1', statusText[props.variant], {'type-small': props.small}, props.class]}>
            <StatusIcon variant={props.variant}/>
            {props.children}
        </span>
    );
}
