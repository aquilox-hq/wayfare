import {createSignal, For, Show} from "solid-js";
import type {Variable} from "../../bindings/wayfare/internal/store/environment";
import {Button, Checkbox, Icon, IconName, Input, Pill, RowAction, Table, TableCell, TableHeading, TableRow} from "../design-system";

// as in Params: the cell is the field

const BLANK: Variable = {key: '', value: '', off: false, secret: false};
const CANNOT_DECRYPT = 'Type it again';

/**
 * Variables that are edited in place, in a closed table, and added with a button.
 * With `include`, each row has a box that switches it off.
 * With `typed`, each row also says whether it is a Default or a Secret variable (a secret
 * is hidden until its eye is clicked). A Secret that could not be decrypted (`locked`) says
 * so in place of its value, and stays Secret until a new one is typed.
 */
export function VariableTable(props: {rows: Variable[]; onChange: (rows: Variable[]) => void; include?: boolean; typed?: boolean}) {
    // the rows whose secret value is showing
    const [shown, setShown] = createSignal<ReadonlySet<number>>(new Set());
    const toggleShown = (index: number) => setShown((now) => {
        const next = new Set(now);
        if (!next.delete(index)) next.add(index);
        return next;
    });

    const change = (index: number, part: Partial<Variable>) => {
        const next = [...props.rows];
        next[index] = {...next[index], ...part};
        props.onChange(next);
    };
    const remove = (index: number) => {
        setShown(new Set<number>());
        props.onChange(props.rows.filter((_, i) => i !== index));
    };

    return (
        <>
        <Table variant="closed">
            <thead>
                <tr>
                    <Show when={props.include}>
                        <TableHeading class="w-10"><span class="sr-only">Include</span></TableHeading>
                    </Show>
                    <TableHeading class="w-2/5">Name</TableHeading>
                    <TableHeading>Value</TableHeading>
                    <Show when={props.typed}>
                        <TableHeading class="w-24">Type</TableHeading>
                    </Show>
                    <TableHeading class="w-6"><span class="sr-only">Remove</span></TableHeading>
                </tr>
            </thead>
            <tbody>
                {/* keyed by position, so that a row keeps the focus as it is typed in */}
                <For each={props.rows} keyed={false}>
                    {(row, index) => (
                        <TableRow>
                            <Show when={props.include}>
                                <TableCell class="text-center">
                                    <Checkbox
                                        aria-label="Include variable"
                                        checked={!row().off}
                                        onChange={(e) => change(index, {off: !e.currentTarget.checked})}
                                    />
                                </TableCell>
                            </Show>
                            <For each={['key', 'value'] as const}>
                                {(field) => (
                                    <TableCell>
                                        <div class="relative">
                                            <Input
                                                cell
                                                type={field === 'value' && row().secret && !shown().has(index) ? 'password' : 'text'}
                                                class={{'pr-8': field === 'value' && row().secret}}
                                                aria-label={field === 'key' ? 'Variable name' : 'Variable value'}
                                                spellcheck="false"
                                                value={row()[field]}
                                                placeholder={field === 'value' && row().locked ? CANNOT_DECRYPT : undefined}
                                                onInput={(e) => change(index, field === 'key' ? {key: e.currentTarget.value} : {value: e.currentTarget.value, locked: undefined})}
                                            />
                                            <Show when={field === 'value' && row().secret}>
                                                <RowAction
                                                    icon={shown().has(index) ? IconName.EyeSlash : IconName.Eye}
                                                    label={shown().has(index) ? 'Hide value' : 'Show value'}
                                                    reveal="always"
                                                    class="absolute inset-y-0 right-1 my-auto"
                                                    onClick={() => toggleShown(index)}
                                                />
                                            </Show>
                                        </div>
                                    </TableCell>
                                )}
                            </For>
                            <Show when={props.typed}>
                                <TableCell>
                                    <Pill
                                        variant={row().secret ? 'warning' : 'muted'}
                                        label={`Type: ${row().secret ? 'Secret' : 'Default'}. Click to change`}
                                        onClick={row().locked ? undefined : () => change(index, {secret: !row().secret})}
                                    >
                                        {row().secret ? 'Secret' : 'Default'}
                                    </Pill>
                                </TableCell>
                            </Show>
                            <TableCell>
                                <RowAction icon={IconName.Close} label="Remove variable" onClick={() => remove(index)}/>
                            </TableCell>
                        </TableRow>
                    )}
                </For>
            </tbody>
        </Table>
        <div>
            <Button variant="link" regular onClick={() => props.onChange([...props.rows, {...BLANK}])}><Icon name={IconName.Plus} size="sm"/>Add variable</Button>
        </div>
        </>
    );
}
