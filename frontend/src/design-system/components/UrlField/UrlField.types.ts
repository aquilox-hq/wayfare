import type {JSX} from "@solidjs/web";
import type {Method} from "../../../lib/method";

export type UrlFieldProps = Omit<JSX.InputHTMLAttributes<HTMLInputElement>, 'value' | 'class'> & {
    value: string;
    method: Method;
    onMethod: (method: Method) => void;
    /** Whether a `{{name}}` has a value; one that has none is marked as a mistake. */
    known: (name: string) => boolean;
    class?: string;
};
