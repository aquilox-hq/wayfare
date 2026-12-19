
export const headings = {
    subtitle: 'type-subtitle text-foreground',
    label: 'type-label text-muted',
};

// How much of a column a panel takes: all that is left, or what it needs up to
// 40%. A folded panel takes only its header.
export const sizes = {
    fill: 'min-h-40 flex-1',
    part: 'max-h-[40%] min-h-24 flex-none',
    auto: 'flex-none',
};
