import type {ListRowMark, ListRowSize} from "./ListRow.types";
import {sizes, marks} from "./ListRow.styles";

/**
 * The look of a row in a list that acts when clicked: a hover wash, and `selected`
 * when it is the one marked by aria-current or aria-selected. A class, not a
 * component, as the row may be a <button>, a <summary> or a tab; its layout
 * (flex, gap) goes beside it.
 */
export function listRow(size: ListRowSize, mark?: ListRowMark): string {
    return ['focus-ring w-full text-left hover:bg-row-hover', sizes[size], mark ? marks[mark] : ''].filter(Boolean).join(' ');
}
