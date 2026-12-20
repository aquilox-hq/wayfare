import {For, Show} from "solid-js";
import {Button} from "../Button";
import {Icon, IconName} from "../../icons/Icon";
import {StatusIcon} from "../StatusIcon";
import {Table, TableCell, TableHeading, TableRow} from "../Table";
import type {ReadOnlyTableProps} from "./ReadOnlyTable.types";
import {cell} from "./ReadOnlyTable.styles";

/**
 * Names and values that are only read. `menu` is the right-click menu of each.
 * With `onRemove`, every row ends in a button that removes it.
 */
export function ReadOnlyTable(props: ReadOnlyTableProps) {
    return (
        <Table variant="striped">
            <thead>
                <tr>
                    <TableHeading class="w-3/10">{props.headings[0]}</TableHeading>
                    <TableHeading>{props.headings[1]}</TableHeading>
                    <Show when={props.onRemove}>
                        <TableHeading class="w-10"><span class="sr-only">Remove</span></TableHeading>
                    </Show>
                </tr>
            </thead>
            <tbody>
                <For each={props.rows}>
                    {(row) => (
                        <TableRow class="h-cell type-code">
                            <TableCell class={cell} data-menu={props.menu}>{row.name}</TableCell>
                            <TableCell class={cell}>
                                <div class="flex items-center gap-1" data-menu={props.menu}>
                                    <Show when={row.status}>{(status) => <StatusIcon variant={status()}/>}</Show>
                                    <span>{row.value}</span>
                                </div>
                                <Show when={row.note}>
                                    <div class="type-small text-faint" data-menu={props.menu}>{row.note}</div>
                                </Show>
                            </TableCell>
                            <Show when={props.onRemove}>
                                <TableCell class={cell}>
                                    <Button variant="ghost" size="icon" class="-my-0.5" aria-label={`Remove ${row.name}`} title="Remove" onClick={() => props.onRemove?.(row)}>
                                        <Icon name={IconName.Close} size="sm"/>
                                    </Button>
                                </TableCell>
                            </Show>
                        </TableRow>
                    )}
                </For>
            </tbody>
        </Table>
    );
}
