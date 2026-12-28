import type {ParentProps} from "solid-js";
import type {JSX} from "@solidjs/web";

export type InputProps = JSX.InputHTMLAttributes<HTMLInputElement> & {
    cell?: boolean;
    /** As high as an `sm` button, to stand beside one in an ActionRow. */
    short?: boolean;
    plain?: boolean;
    /** Its own text and ground are not drawn, only its caret and selection: what lies under it shows them, as in a VariableInput. */
    seeThrough?: boolean;
    search?: boolean;
    /** With `search`: room at its start for a 14px icon, which is drawn over it. */
    iconRoom?: boolean;
};
export type FieldProps = ParentProps<{label: string; class?: string}>;
