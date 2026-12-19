import type {JSX} from "@solidjs/web";

export type DisclosureProps = Omit<JSX.ButtonHTMLAttributes<HTMLButtonElement>, 'onClick'> & {
    open: boolean;
    /** The id of what it shows and hides. */
    controls: string;
    onToggle: () => void;
};
