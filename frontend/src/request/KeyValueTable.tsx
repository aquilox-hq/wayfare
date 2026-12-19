import {For, Show} from "solid-js";
import {CellButton, Checkbox, IconName, Input, RowAction, Table, TableCell, TableHeading, TableRow, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {fileName, isBlank, type Row} from "../lib/rows";
import {chooseRowFile, clearRowFile, removeRow, setCell, toggleRow, type Table as EditedTable} from "./editing";

export function KeyValueTable(props: {table: EditedTable; rows: Row[]; noun: string; descriptions?: boolean; files?: boolean}) {
    const variables = () => [...variableNames()];

    return (
        <Table variant="closed">
            <thead>
                <tr>
                    <TableHeading class="w-10"><span class="sr-only">Include</span></TableHeading>
                    <TableHeading>Key</TableHeading>
                    <TableHeading>Value</TableHeading>
                    <Show when={props.descriptions}><TableHeading>Description</TableHeading></Show>
                    <TableHeading class="w-6"><span class="sr-only">Remove</span></TableHeading>
                </tr>
            </thead>
            <tbody>
                {/* keyed by position: editing the URL replaces the row objects */}
                <For each={props.rows} keyed={false}>
                    {(row, index) => (
                        <TableRow>
                            <TableCell class="text-center">
                                <Checkbox
                                    aria-label={`Include ${props.noun}`}
                                    checked={row().on}
                                    onChange={(e) => toggleRow(props.table, index, e.currentTarget.checked)}
                                />
                            </TableCell>
                            <For each={props.descriptions ? (['key', 'value', 'description'] as const) : (['key', 'value'] as const)}>
                                {(field) => (
                                    <TableCell>
                                        <div class="flex items-center gap-1">
                                            <Show
                                                when={field === 'value' && row().isFile}
                                                fallback={
                                                    // a description is not sent, so no variable is filled into it
                                                    field === 'description' ? (
                                                        <Input
                                                            cell
                                                            plain
                                                            type="text"
                                                            aria-label={`${props.noun} ${field}`}
                                                            spellcheck="false"
                                                            value={row()[field] ?? ''}
                                                            onInput={(e) => setCell(props.table, index, field, e.currentTarget.value)}
                                                        />
                                                    ) : (
                                                        <VariableInput
                                                            cell
                                                            type="text"
                                                            aria-label={`${props.noun} ${field}`}
                                                            spellcheck="false"
                                                            placeholder={isBlank(row()) ? (field === 'key' ? 'Key' : 'Value') : ''}
                                                            variables={variables()}
                                                            value={row()[field]}
                                                            onInput={(e) => setCell(props.table, index, field, e.currentTarget.value)}
                                                        />
                                                    )
                                                }
                                            >
                                                <CellButton
                                                    class="flex-1"
                                                    title={row().value}
                                                    aria-label={`Change file: ${row().value}`}
                                                    onClick={() => chooseRowFile(index)}
                                                >
                                                    {fileName(row().value)}
                                                </CellButton>
                                            </Show>
                                            <Show when={props.files && field === 'value'}>
                                                <RowAction
                                                    icon={IconName.Paperclip}
                                                    label="Send a file"
                                                    title={row().isFile ? 'Send text instead' : 'Send a file'}
                                                    reveal="always"
                                                    pressed={row().isFile}
                                                    onClick={() => (row().isFile ? clearRowFile(index) : chooseRowFile(index))}
                                                />
                                            </Show>
                                        </div>
                                    </TableCell>
                                )}
                            </For>
                            <TableCell>
                                {/* the blank row at the end, where a new one is typed, has nothing to remove */}
                                <RowAction
                                    icon={IconName.Close}
                                    label={`Remove ${props.noun}`}
                                    class={{invisible: index === props.rows.length - 1}}
                                    onClick={() => removeRow(props.table, index)}
                                />
                            </TableCell>
                        </TableRow>
                    )}
                </For>
            </tbody>
        </Table>
    );
}
