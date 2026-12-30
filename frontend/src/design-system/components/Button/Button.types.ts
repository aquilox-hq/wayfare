import type {JSX} from "@solidjs/web";

export type ButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {
    /**
     * primary and secondary (the default) are filled, outline and danger are bordered,
     * ghost has neither. alert is the primary button where its action needs care,
     * such as a send to a protected environment. link is underlined text within a line: it takes that
     * line's type, and no size. quietLink is the same in grey, for an action that is seldom needed.
     */
    variant?: 'primary' | 'alert' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'link' | 'quietLink';
    size?: 'icon' | 'tool' | 'xs' | 'sm' | 'md';
    /** The label in the regular weight, where bold would be heavy beside its neighbours. */
    regular?: boolean;
    /** It opens a page in the browser, which an arrow after the label says. */
    external?: boolean;
};
