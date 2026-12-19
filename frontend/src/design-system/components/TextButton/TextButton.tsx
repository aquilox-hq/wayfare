import {omit} from "solid-js";
import type {TextButtonProps} from "./TextButton.types";

/**
 * A button that reads as the text it holds, such as a request's name in a row
 * that a click picks: no frame, no fill, only the focus ring. Its layout goes on
 * `class`; its words take their look from Text.
 */
export function TextButton(props: TextButtonProps) {
    const rest = omit(props, 'class');
    return <button type="button" {...rest} class={['focus-ring min-w-0 rounded-sm text-left disabled:cursor-default', props.class]}/>;
}
