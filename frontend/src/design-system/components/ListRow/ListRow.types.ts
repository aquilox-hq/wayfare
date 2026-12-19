import type {JSX} from "@solidjs/web";


/**
 * How a list row is marked: chosen, by the attribute that says so (`current`,
 * `selected`), or `lifted` while it is dragged to a new place.
 */
export type ListRowMark = 'current' | 'selected' | 'lifted';

export type ListRowSize = 'row' | 'tool' | 'item' | 'add' | 'option' | 'step';

export type ListRowButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {
    size: ListRowSize;
    mark?: ListRowMark;
};
