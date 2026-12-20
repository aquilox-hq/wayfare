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
export const surfaces: Record<BarSurface, string> = {
    surface: 'bg-surface',
    pane: 'bg-pane',
    well: 'bg-well',
    raised: 'bg-raised',
};
