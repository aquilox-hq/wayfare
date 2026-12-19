import type {ListRowMark} from "./ListRow.types";

// Full class names, so Tailwind can find them.
export const sizes = {
    // a saved request, a folder, a history entry: 26px, inset in the list
    row: 'min-h-row rounded-sm px-2',
    // a tool pinned to the foot of the sidebar: full width and square
    tool: 'min-h-8 px-4 type-small',
    // an item in a dialog's own list, such as an environment
    item: 'rounded-md px-3 py-2 text-muted',
    // a place to add one more of a dialog's list, such as New environment
    add: 'rounded-md border border-dashed border-border px-3 py-2 text-muted hover:text-foreground',
    // an option in the command palette's list, chosen with the arrow keys or the pointer
    option: 'h-cell cursor-pointer rounded-sm px-2',
    // a request in a runner's list, its name over its URL: 44px, full width, lined in a Divided list
    step: 'min-h-11 px-4 py-2',
};
export const marks: Record<ListRowMark, string> = {
    current: 'aria-[current=true]:bg-selected aria-[current=true]:hover:bg-selected',
    selected: 'aria-selected:bg-selected aria-selected:text-foreground',
    lifted: 'opacity-40',
};
