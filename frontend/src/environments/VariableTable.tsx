import {createSignal, For, Show} from "solid-js";
import type {Variable} from "../../bindings/wayfare/internal/store/environment";
import {Button, Checkbox, Icon, IconName, RowAction, Table, TableCell, TableHeading, TableRow} from "../design-system";

// as in Params: the cell is the field
const input = 'focus-field h-[26px] w-full rounded-md px-2 type-code placeholder:text-faint';

const BLANK: Variable = {key: '', value: '', off: false, secret: false};

/**
 * Variables that are edited in place, in a closed table, and added with a button.
 * With `include`, each row has a box that switches it off.
 * With `typed`, each row also says whether it is a Default or a Secret variable (a secret
 * is hidden until its eye is clicked).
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
                                            <input
                                                type={field === 'value' && row().secret && !shown().has(index) ? 'password' : 'text'}
                                                class={[input, {'pr-8': field === 'value' && row().secret}]}
                                                aria-label={field === 'key' ? 'Variable name' : 'Variable value'}
                                                autocomplete="off"
                                                spellcheck="false"
                                                value={row()[field]}
                                                onInput={(e) => change(index, {[field]: e.currentTarget.value})}
                                            />
                                            <Show when={field === 'value' && row().secret}>
                                                <button
                                                    type="button"
                                                    class="focus-ring absolute inset-y-0 right-1 my-auto flex size-6 items-center justify-center rounded-sm text-faint hover:text-foreground"
                                                    aria-label={shown().has(index) ? 'Hide value' : 'Show value'}
                                                    onClick={() => toggleShown(index)}
                                                >
                                                    <Icon name={shown().has(index) ? IconName.EyeSlash : IconName.Eye} size="sm"/>
                                                </button>
                                            </Show>
                                        </div>
                                    </TableCell>
                                )}
                            </For>
                            <Show when={props.typed}>
                                <TableCell>
                                    <button
                                        type="button"
                                        class={['focus-ring rounded-full px-2.5 py-0.5 type-small', row().secret ? 'bg-warning/15 text-warning' : 'bg-selected text-muted']}
                                        aria-label={`Type: ${row().secret ? 'Secret' : 'Default'}. Click to change`}
                                        onClick={() => change(index, {secret: !row().secret})}
                                    >
                                        {row().secret ? 'Secret' : 'Default'}
                                    </button>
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
            <Button variant="link" class="type-small" onClick={() => props.onChange([...props.rows, {...BLANK}])}><Icon name={IconName.Plus} size="sm"/>Add variable</Button>
        </div>
        </>
    );
}
