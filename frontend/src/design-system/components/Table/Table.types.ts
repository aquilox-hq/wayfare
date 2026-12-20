import type {JSX} from "@solidjs/web";
import type {TextTone, TextVariant} from "../../primitives/Text";

/**
 * The three designs a table comes in (DESIGN.md, "Tables"):
 * - closed: edited, such as Params. A border round it, a tinted heading, a line between rows.
 * - striped: only read, short, such as a response's headers. Every second row tinted, no lines.
 * - lined: only read, long, such as a run's steps. A line between rows; its heading can stick.
 */
export type TableVariant = 'closed' | 'striped' | 'lined';

/** What a row of a run's steps, or a send in the console, is tinted for: one that failed, or one going out. */
export type TableRowMark = 'failed' | 'sending';

export type TableRowProps = JSX.HTMLAttributes<HTMLTableRowElement> & {
    mark?: TableRowMark;
    /** The row a click picks, to look at it closely: a hover wash and a pointer. */
    pickable?: boolean;
    /** The row picked: `selected`, with an accent edge on its first cell, over any mark. */
    picked?: boolean;
};

/** A cell's type and colour, from the tokens; left out, the table's own. */
export type CellLook = {variant?: TextVariant; tone?: TextTone};

export type TableProps = {
    variant: TableVariant;
    children: JSX.Element;
    /** All its rows, the heading's too, for a table that draws only some; each then gives its `aria-rowindex`. */
    rowCount?: number;
};
export type TableHeadingProps = JSX.ThHTMLAttributes<HTMLTableCellElement> & {sticky?: boolean};
export type TableCellProps = JSX.TdHTMLAttributes<HTMLTableCellElement> & CellLook;
export type TableRowHeadingProps = JSX.ThHTMLAttributes<HTMLTableCellElement> & CellLook;
export type CellButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement>;
