// A run's tables hold a row for each step, thousands in a long run, so only the
// rows in view are drawn (lib/window). Every row is one height: the columns are
// fixed, and what does not fit is cut off.
import {createMemo, createSignal, flush, onSettled} from "solid-js";
import {drawnRows, scrollToShow, visibleRows} from "../lib/window";

const SPARE = 8;
/** A row's height (the `cell` size of the tokens) until one has been drawn and measured. */
const ROW_HEIGHT = 30;

/**
 * The rows to draw of a table of `count` rows. Give `attach` to the element that
 * scrolls it. `keep` is a row drawn wherever it is, so that the picked one keeps
 * the focus when scrolled out of view; -1 for none.
 */
export function createRows(count: () => number, keep: () => number) {
    const [top, setTop] = createSignal(0);
    const [view, setView] = createSignal(0);
    const [height, setHeight] = createSignal(ROW_HEIGHT);
    let scroller!: HTMLElement;

    // what is under the sticky heading
    const headHeight = () => scroller.querySelector('thead')?.offsetHeight ?? 0;
    const measure = () => {
        const focused = document.activeElement instanceof HTMLElement && scroller.contains(document.activeElement) ? document.activeElement : undefined;
        setTop(scroller.scrollTop);
        setView(Math.max(0, scroller.clientHeight - headHeight()));
        // none is measured while the table is folded away
        const row = scroller.querySelector('tbody tr[aria-rowindex]')?.getBoundingClientRect().height;
        if (row) setHeight(row);
        // Redrawing may take the kept row out of the table and put it back, which
        // drops the focus it holds: redraw now, and give the focus back.
        flush();
        if (focused?.isConnected && document.activeElement !== focused) focused.focus({preventScroll: true});
    };

    onSettled(() => {
        const observer = new ResizeObserver(measure);
        observer.observe(scroller);
        scroller.addEventListener('scroll', measure, {passive: true});
        return () => {
            observer.disconnect();
            scroller.removeEventListener('scroll', measure);
        };
    });

    // the same range is the same value, so that scrolling within a row redraws nothing
    const range = createMemo(() => visibleRows(top(), view(), height(), count(), SPARE), {equals: (a, b) => a.start === b.start && a.end === b.end});
    const drawn = createMemo(() => drawnRows(range(), keep(), count()));

    return {
        attach: (element: HTMLElement) => { scroller = element; },
        drawn,
        /** The sizes `reveal` goes by, 0 high until measured: what follows a row reads them, to scroll again once they are known. */
        sizes: () => [view(), height()] as const,
        /** The empty space above the drawn row at place `at`, for those left out. */
        gapBefore: (at: number) => (drawn()[at] - (at ? drawn()[at - 1] : -1) - 1) * height(),
        /** The empty space under the last drawn row. */
        gapAfter: () => (count() - (drawn().at(-1) ?? -1) - 1) * height(),
        /** Scrolls to a row, drawn or not. */
        reveal: (row: number) => {
            scroller.scrollTop = scrollToShow(scroller.scrollTop, scroller.clientHeight - headHeight(), height(), row);
        },
    };
}
