// Which rows of a long table to draw, when its rows are all one height: those
// in view and a few on each side, the rest left as empty space.

export interface RowRange {
    /** The first row drawn. */
    start: number;
    /** One past the last row drawn. */
    end: number;
}

/**
 * The rows in view, with `spare` more on each side so that scrolling and Tab
 * find the next one already there.
 */
export function visibleRows(scrollTop: number, viewHeight: number, rowHeight: number, count: number, spare: number): RowRange {
    // the list may have just become shorter than where it is scrolled to
    const first = Math.min(Math.floor(scrollTop / rowHeight), Math.max(0, count - Math.ceil(viewHeight / rowHeight)));
    // one more than fits, as the first and the last are both partly in view
    const inView = Math.ceil(viewHeight / rowHeight) + 1;
    return {start: Math.max(0, first - spare), end: Math.min(count, first + inView + spare)};
}

/** The rows to draw, in order: the range, and `keep` wherever it is (-1 for none). */
export function drawnRows({start, end}: RowRange, keep: number, count: number) {
    const rows = Array.from({length: Math.max(0, end - start)}, (_, i) => start + i);
    if (keep < 0 || keep >= count || (keep >= start && keep < end)) return rows;
    return keep < start ? [keep, ...rows] : [...rows, keep];
}

/** Where to scroll so that a row is wholly in view; unchanged if it already is. */
export function scrollToShow(scrollTop: number, viewHeight: number, rowHeight: number, row: number) {
    const top = row * rowHeight;
    if (top < scrollTop) return top;
    return Math.max(scrollTop, top + rowHeight - viewHeight);
}
