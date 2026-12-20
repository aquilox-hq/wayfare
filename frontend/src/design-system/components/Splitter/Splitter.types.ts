
/**
 * Which way the divider runs, as ARIA names it. A vertical one stands between
 * two sides and sets the width of the one before it. A horizontal one lies
 * between a region and a panel below it, and sets the height of that panel, so
 * that dragging it up makes the panel taller.
 */
export type SplitterOrientation = 'vertical' | 'horizontal';

export type SplitterProps = {
    label: string;
    /** Vertical unless said. */
    orientation?: SplitterOrientation;
    min: number;
    max?: number;
    /** Size the other side always keeps. */
    reserve: number;
    /** Given the new size, in pixels: a width if vertical, a height if horizontal. */
    onResize: (size: number) => void;
    onReset: () => void;
};
