import type {JSX} from "@solidjs/web";

export type FloatingProps = JSX.HTMLAttributes<HTMLDivElement> & {
    /** A line of text and an action, such as how much of a body is shown: wider and shorter padding than a list's. */
    badge?: boolean;
    /** Opens a moment later, once what it hangs from has finished growing. */
    late?: boolean;
};
