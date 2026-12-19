import type {JSX} from "@solidjs/web";

export type HighlightProps = JSX.HTMLAttributes<HTMLDivElement> & {
    /** Whether it is the one pointed at. */
    on: boolean;
    'data-autofocus'?: string;
};
