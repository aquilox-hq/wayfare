import type {JSX} from "@solidjs/web";

export type ActionRowProps = {
    /** `label` when its action is one control that a click anywhere on the row is for, such as a switch. */
    as?: 'div' | 'li' | 'label';
    /** What stands before the words, such as an icon or a dot. */
    lead?: JSX.Element;
    title: JSX.Element;
    /** One line, or a sentence or two, under the title. */
    about?: JSX.Element;
    /** What can be done with it, at the right. */
    children?: JSX.Element;
};

export type ActionListProps = {label?: string; children: JSX.Element};
