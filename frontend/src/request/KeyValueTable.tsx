import {For, Show} from "solid-js";
import {Checkbox, Icon, IconName, RowAction, Table, TableCell, TableHeading, TableRow} from "../design-system";
import {fileName, isBlank, type Row} from "../lib/rows";
import {chooseRowFile, clearRowFile, removeRow, setCell, toggleRow, type Table as EditedTable} from "./editing";

const cellInput = 'focus-field h-[26px] w-full rounded-md px-2 placeholder:text-faint';

const rowButton = 'focus-ring rounded-sm px-1 hover:bg-selected hover:text-foreground';

export function KeyValueTable(props: {table: EditedTable; rows: Row[]; noun: string; descriptions?: boolean; files?: boolean}) {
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
                                                    <input
                                                        type="text"
                                                        class={[cellInput, field === 'description' ? 'text-muted' : 'type-code']}
                                                        aria-label={`${props.noun} ${field}`}
                                                        autocomplete="off"
                                                        spellcheck="false"
                                                        placeholder={isBlank(row()) && field !== 'description' ? (field === 'key' ? 'Key' : 'Value') : ''}
                                                        value={row()[field] ?? ''}
                                                        onInput={(e) => setCell(props.table, index, field, e.currentTarget.value)}
                                                    />
                                                }
                                            >
                                                <button
                                                    type="button"
                                                    class={[rowButton, 'h-[26px] min-w-0 flex-1 truncate px-2 text-left type-code']}
                                                    title={row().value}
                                                    aria-label={`Change file: ${row().value}`}
                                                    onClick={() => chooseRowFile(index)}
                                                >
                                                    {fileName(row().value)}
                                                </button>
                                            </Show>
                                            <Show when={props.files && field === 'value'}>
                                                <button
                                                    type="button"
                                                    class={[rowButton, 'flex-none py-1', row().isFile ? 'text-accent' : 'text-faint']}
                                                    aria-label="Send a file"
                                                    aria-pressed={row().isFile ? 'true' : 'false'}
                                                    title={row().isFile ? 'Send text instead' : 'Send a file'}
                                                    onClick={() => (row().isFile ? clearRowFile(index) : chooseRowFile(index))}
                                                >
                                                    <Icon name={IconName.Paperclip} size="sm"/>
                                                </button>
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
