import type {SplitterOrientation} from "./Splitter.types";

// The grab area is 8px across and takes no room, as its negative margins give
// back what it is given; the 2px line drawn in its middle shows on hover and
// while dragging. A vertical one sits over the hairline its panes already draw.
// A horizontal one draws its own, always shown (before:), as the panel under it
// has none; the 2px line covers it on hover. Full class names, so Tailwind can
// find them.
export const orientations: Record<SplitterOrientation, string> = {
    vertical: '-mx-1 w-2 cursor-col-resize after:mx-auto after:w-0.5',
    horizontal: '-my-1 h-2 cursor-row-resize before:absolute before:inset-x-0 before:top-1/2 before:h-px before:bg-border after:my-auto after:h-0.5',
};

export const base = 'focus-ring relative z-raised flex-none touch-none after:absolute after:inset-0 hover:after:bg-border-strong active:after:bg-accent';
