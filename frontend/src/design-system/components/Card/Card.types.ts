import type {JSX} from "@solidjs/web";

/** The ground a card sits on (DESIGN.md, "Color · Surfaces"). */
export type CardSurface = 'surface' | 'field' | 'raised' | 'ground' | 'none';

export type CardProps = JSX.HTMLAttributes<HTMLElement> & {
    as?: 'div' | 'section' | 'aside' | 'ul' | 'li' | 'pre' | 'p';
    /** `surface` unless given. */
    surface?: CardSurface;
    /**
     * `soft` (the default) is a `border` hairline; `strong`, in `border-strong`, is for a
     * card floating over other content, such as a tool group; `none` is a tinted box
     * with no edge, such as a note.
     */
    edge?: 'soft' | 'strong' | 'none';
};
