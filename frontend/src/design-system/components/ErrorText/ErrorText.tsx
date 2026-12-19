import type {ErrorTextProps} from "./ErrorText.types";

/**
 * What went wrong, as a sentence where the user acted: under a field, a form or a list.
 * Read out when it appears, and selectable so it can be copied.
 */
export function ErrorText(props: ErrorTextProps) {
    return (
        <p class={['type-small break-words text-danger select-text', props.class]} role="alert">
            {props.children}
        </p>
    );
}
