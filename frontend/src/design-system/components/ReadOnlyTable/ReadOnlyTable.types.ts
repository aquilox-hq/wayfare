
export type ReadOnlyRow = {
    name: string;
    value: string;
    /** A green check or a red cross before the value, which still says the same in words. */
    status?: 'success' | 'danger';
    /** A fainter line under the value. */
    note?: string;
};

export type ReadOnlyTableProps = {headings: [string, string]; rows: ReadOnlyRow[]; menu: string; onRemove?: (row: ReadOnlyRow) => void};
