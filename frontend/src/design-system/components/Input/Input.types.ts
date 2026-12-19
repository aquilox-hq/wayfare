import type {ParentProps} from "solid-js";
import type {JSX} from "@solidjs/web";

export type InputProps = JSX.InputHTMLAttributes<HTMLInputElement> & {cell?: boolean; plain?: boolean; search?: boolean};
export type FieldProps = ParentProps<{label: string; class?: string}>;
