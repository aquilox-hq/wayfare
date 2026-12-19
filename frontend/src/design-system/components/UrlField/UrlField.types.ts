import type {JSX} from "@solidjs/web";
import type {Method} from "../../../lib/method";

export type UrlFieldProps = Omit<JSX.InputHTMLAttributes<HTMLInputElement>, 'value' | 'class' | 'onInput' | 'onKeyDown' | 'onBlur'> & {
    value: string;
    method: Method;
    onMethod: (method: Method) => void;
    /** Whether a `{{name}}` has a value; one that has none is marked as a mistake. */
    known: (name: string) => boolean;
    /** The names suggested while a `{{name}}` is typed. */
    variables: string[];
    onInput: (event: InputEvent & {currentTarget: HTMLInputElement}) => void;
    /** Not called for a key that the suggestions used. */
    onKeyDown?: (event: KeyboardEvent) => void;
    class?: string;
};
