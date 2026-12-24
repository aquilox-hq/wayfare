import type {BarEdge, BarSurface} from "./Bar.types";

// Full class names, so Tailwind can find them.
export const edges: Record<BarEdge, string> = {
    top: 'border-t border-border',
    bottom: 'border-b border-border',
    left: 'border-l border-border',
    right: 'border-r border-border',
    none: '',
};
// The same edges at half strength, for a line inside a panel that should not
// compete with the panel's own edges.
export const softEdges: Record<BarEdge, string> = {
    top: 'border-t border-border/50',
    bottom: 'border-b border-border/50',
    left: 'border-l border-border/50',
    right: 'border-r border-border/50',
    none: '',
};
// Placed from inside the border, so -bottom-px covers the hairline too.
export const alertLine = 'relative after:pointer-events-none after:absolute after:inset-x-0 after:-bottom-px after:h-0.5 after:bg-danger';
// `surface` and `well-soft` are lighter than the request side, so the fields on them
// are too: the same `field` would look deeper there than it does beside the URL.
export const surfaces: Record<BarSurface, string> = {
    surface: 'bg-surface [--field:var(--field-soft)]',
    pane: 'bg-pane',
    well: 'bg-well',
    'well-soft': 'bg-well-soft [--field:var(--field-soft)]',
    raised: 'bg-raised',
};
