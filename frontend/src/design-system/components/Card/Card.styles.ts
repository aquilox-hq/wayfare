import type {CardSurface} from "./Card.types";

// Full class names, so Tailwind can find them.
export const edges = {soft: 'border border-border', strong: 'border border-border-strong', none: ''};
export const surfaces: Record<CardSurface, string> = {
    surface: 'bg-surface',
    field: 'bg-field',
    raised: 'bg-raised',
    ground: 'bg-ground',
    none: '',
};
