import {createContext, omit, useContext} from "solid-js";
import {textLook} from "../../primitives/Text";
import type {TableVariant, TableRowMark, TableRowProps, TableProps, TableHeadingProps, TableCellProps, TableRowHeadingProps, CellButtonProps} from "./Table.types";
import {FRAME, tables, headings, rows, cells, marks} from "./Table.styles";

/**
 * The ground of a row marked for how it went, for a row that is not in a table,
 * such as a send in the console, so both are tinted alike.
 */
export const rowMark = (mark: TableRowMark) => marks[mark];

// Each part of a table takes its look from the table it is in.
const Variant = createContext<TableVariant>();

/** A table in one of its three designs. Column widths go on its headings' `class`. */
export function Table(props: TableProps) {
    const table = () => (
        <table class={tables[props.variant]} aria-rowcount={props.rowCount}>{props.children}</table>
    );
    return (
        <Variant value={props.variant}>
            {props.variant === 'closed' ? <div class={FRAME}>{table()}</div> : table()}
        </Variant>
    );
}

/** A column's heading. `sticky` keeps it in view over a lined table that scrolls. */
export function TableHeading(props: TableHeadingProps) {
    const variant = useContext(Variant);
    const rest = omit(props, 'sticky', 'class');
    return (
        <th
            {...rest}
            class={[
                'border-b border-border text-left type-label text-muted',
                headings[variant],
                {'sticky top-0 z-raised bg-surface': props.sticky},
                props.class,
            ]}
        />
    );
}

/** A row of the table's body. Its cells see it as their `group`. */
export function TableRow(props: TableRowProps) {
    const variant = useContext(Variant);
    const rest = omit(props, 'mark', 'pickable', 'picked', 'class');
    return (
        <tr
            {...rest}
            class={[
                'group',
                rows[variant],
                {'cursor-pointer': props.pickable},
                props.picked
                    ? 'bg-selected *:first:shadow-[inset_2px_0_0_var(--color-accent)]'
                    : [props.mark ? rowMark(props.mark) : '', {'hover:bg-row-hover': props.pickable}],
                props.class,
            ]}
        />
    );
}

/** A cell of the table's body. */
export function TableCell(props: TableCellProps) {
    const variant = useContext(Variant);
    const rest = omit(props, 'variant', 'tone', 'class');
    return <td {...rest} class={[cells[variant], textLook(props.variant, props.tone), props.class]}/>;
}

/** The cell that names its row, such as a request's name: a cell to see, a heading to a screen reader. */
export function TableRowHeading(props: TableRowHeadingProps) {
    const variant = useContext(Variant);
    const rest = omit(props, 'variant', 'tone', 'class');
    return <th scope="row" {...rest} class={['text-left font-normal', cells[variant], textLook(props.variant, props.tone), props.class]}/>;
}

/**
 * A button that fills a table cell and reads like its text, such as the name of
 * a file to send, which a click changes.
 */
export function CellButton(props: CellButtonProps) {
    const rest = omit(props, 'class');
    return (
        <button
            type="button"
            {...rest}
            class={['focus-ring h-row min-w-0 truncate rounded-sm px-2 text-left type-code hover:bg-selected hover:text-foreground', props.class]}
        />
    );
}
