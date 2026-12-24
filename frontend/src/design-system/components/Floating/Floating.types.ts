import type {JSX} from "@solidjs/web";

export type FloatingProps = JSX.HTMLAttributes<HTMLDivElement> & {
    /** A line of text and an action, such as how much of a body is shown: wider and shorter padding than a list's. */
    badge?: boolean;
    /** Only fades in, starting just after the field it opens around grows and ending with it (`duration-grow`). */
    around?: boolean;
};
