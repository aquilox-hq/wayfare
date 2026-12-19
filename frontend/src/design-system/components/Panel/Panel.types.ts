import type {JSX} from "@solidjs/web";
import type {headings, sizes} from "./Panel.styles";

export type PanelProps = {
    id: string;
    title: string;
    heading?: keyof typeof headings;
    size?: keyof typeof sizes;
    foldable?: boolean;
    open?: boolean;
    onToggle?: (open: boolean) => void;
    /** Shown after the title, in the header. */
    actions?: JSX.Element;
    children: JSX.Element;
};
