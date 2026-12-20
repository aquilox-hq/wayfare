import type {SplitterOrientation} from "./Splitter.types";

// The grab area is 8px across and takes no room, as its negative margins give
// back what it is given; the 2px line drawn in its middle shows on hover and
// while dragging. It sits over the hairline its panes already draw, such as the
// console's own top edge, which so comes and goes with the panel. Full class
// names, so Tailwind can find them.
export const orientations: Record<SplitterOrientation, string> = {
    vertical: '-mx-1 w-2 cursor-col-resize after:mx-auto after:w-0.5',
    horizontal: '-my-1 h-2 cursor-row-resize after:my-auto after:h-0.5',
};

export const base = 'focus-ring relative z-raised flex-none touch-none after:absolute after:inset-0 hover:after:bg-border-strong active:after:bg-accent';
