import type {JSX} from "@solidjs/web";

export type ButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {
    /**
     * primary and secondary (the default) are filled, outline and danger are bordered,
     * ghost has neither. link is underlined text within a line: it takes that
     * line's type, and no size.
     */
    variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'link';
    size?: 'icon' | 'tool' | 'xs' | 'sm' | 'md';
    /** The label in the regular weight, where bold would be heavy beside its neighbours. */
    regular?: boolean;
};
