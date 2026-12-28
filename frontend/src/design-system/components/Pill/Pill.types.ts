import type {JSX} from "@solidjs/web";
import type {variants} from "./Pill.styles";

export type PillProps = {
    variant?: keyof typeof variants;
    mono?: boolean;
    /** Smaller and in mono, for a row of a dense log such as the console's. */
    dense?: boolean;
    title?: string;
    /** Makes the pill a button that changes what it says, such as a variable's Default or Secret. */
    onClick?: () => void;
    /** What a click does, for a screen reader, when the pill is a button. */
    label?: string;
    /** Layout only, such as a minimum width. */
    class?: string;
    children: JSX.Element;
};
