import type {TableVariant, TableRowMark} from "./Table.types";

// only a closed table has a frame
export const FRAME = 'overflow-hidden rounded-md border border-border';
// A table whose lines or tints are on its cells keeps them apart (border-separate):
// a sticky heading keeps its line only there, and a row cannot have rounded corners.
export const tables: Record<TableVariant, string> = {
    closed: 'w-full table-fixed border-collapse',
    striped: 'w-full table-fixed border-separate border-spacing-0',
    lined: 'w-full table-fixed border-separate border-spacing-0',
};
export const headings: Record<TableVariant, string> = {
    closed: 'h-7 bg-surface px-2',
    striped: 'h-7 px-2',
    lined: 'h-8 px-3',
};
export const rows: Record<TableVariant, string> = {
    closed: 'h-cell border-b border-border last:border-b-0',
    striped: '',
    // 30px unless what is in it wraps
    lined: 'h-cell',
};
export const cells: Record<TableVariant, string> = {
    // what is edited fills the cell
    closed: '',
    striped: 'px-2 py-1 align-top group-even:bg-surface first:rounded-l-sm last:rounded-r-sm',
    // ruled under every row but the last; each table gives its row height
    lined: 'border-b border-border px-3 group-last:border-b-0',
};

// Full class names, so Tailwind can find them.
export const marks: Record<TableRowMark, string> = {
    failed: 'bg-danger-tint',
    sending: 'bg-accent-wash',
};
