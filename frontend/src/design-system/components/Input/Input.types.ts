import type {ParentProps} from "solid-js";
import type {JSX} from "@solidjs/web";

export type InputProps = JSX.InputHTMLAttributes<HTMLInputElement> & {
    cell?: boolean;
    plain?: boolean;
    search?: boolean;
    /** With `search`: room at its start for a 14px icon, which is drawn over it. */
    iconRoom?: boolean;
};
export type FieldProps = ParentProps<{label: string; class?: string}>;
