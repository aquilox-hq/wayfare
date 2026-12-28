import type {JSX} from "@solidjs/web";

export type PageSectionProps = {
    title: string;
    /** What stands at the right of the heading, such as a link to a guide. */
    action?: JSX.Element;
    children: JSX.Element;
};
