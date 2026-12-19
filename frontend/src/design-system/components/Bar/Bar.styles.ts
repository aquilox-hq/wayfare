import type {BarEdge, BarSurface} from "./Bar.types";

// Full class names, so Tailwind can find them.
export const edges: Record<BarEdge, string> = {
    top: 'border-t border-border',
    bottom: 'border-b border-border',
    left: 'border-l border-border',
    right: 'border-r border-border',
    none: '',
};
export const surfaces: Record<BarSurface, string> = {
    surface: 'bg-surface',
    pane: 'bg-pane',
    well: 'bg-well',
    raised: 'bg-raised',
};
