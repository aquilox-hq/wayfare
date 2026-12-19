import {For, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {MethodTag, StatusText, Table, TableCell, TableHeading, TableRow, TableRowHeading} from "../design-system";
import {formatTime} from "../lib/format";
import {countVariant, testCount} from "./results";
import {QUEUED, type Runner, type RunStepView} from "./runner";

// stays in sight while the log scrolls under it
// the row's height
const cell = 'h-[34px]';

/** What a step's status column says. */
function status(step: RunStepView) {
    switch (step.state) {
        case QUEUED: return 'Queued';
        case State.Sending: return 'Sending…';
        case State.NotRun: return 'Not run';
    }
    if (step.error) return step.error;
    const failure = step.outcome?.response.failure;
    if (failure) return failure.title;
    if (step.outcome?.pre?.error) return 'Before script failed';
    return step.outcome?.response.line ?? '';
}

/** Every step of a run, in the order sent. */
export function RunLog(props: {runner: Runner; onSelect?: (step: number) => void}) {
    const items = () => props.runner.ran.length;
    return (
        <Table variant="lined">
            <thead>
                <tr>
                    <TableHeading sticky class="w-12">#</TableHeading>
                    <TableHeading sticky>Request</TableHeading>
                    <TableHeading sticky class="w-[28%]">Status</TableHeading>
                    <TableHeading sticky class="w-24 text-right">Time</TableHeading>
                    <TableHeading sticky class="w-24 text-right">Tests</TableHeading>
                </tr>
            </thead>
            <tbody>
                <For each={props.runner.steps} keyed={false}>
                    {(step, n) => {
                        const row = () => props.runner.ran[n % items()];
                        const tests = () => testCount(step());
                        const ended = () => step().state === State.Passed || step().state === State.Failed;
                        return (
                            // a finished row is picked by a click anywhere on it; its button, which the click also reaches, is there for the keys
                            <TableRow
                                class={[props.runner.selected === n ? 'bg-selected' : [
                                    {'bg-danger/8': step().state === State.Failed, 'bg-accent-wash': step().state === State.Sending},
                                    {'cursor-pointer hover:bg-selected/50': ended() && !!props.onSelect},
                                ]]}
                                onClick={() => { if (ended()) props.onSelect?.(n); }}
                            >
                                <TableCell class={[cell, 'type-code-sm text-faint']}>
                                    {props.runner.iterations > 1 ? `${Math.floor(n / items()) + 1}.${(n % items()) + 1}` : n + 1}
                                </TableCell>
                                <TableRowHeading class={cell}>
                                    <button
                                        type="button"
                                        class="focus-ring flex w-full min-w-0 items-center gap-2 rounded-sm text-left disabled:cursor-default"
                                        // a finished row can be looked at while the run goes on
                                        disabled={!ended() || !props.onSelect}
                                        aria-pressed={props.runner.selected === n ? 'true' : 'false'}
                                    >
                                        <MethodTag method={row().method} width="md"/>
                                        <span class={['truncate', {'text-muted': !ended()}]}>{row().name}</span>
                                    </button>
                                </TableRowHeading>
                                <TableCell class={[cell, 'truncate', {
                                    'text-danger': step().state === State.Failed && !!(step().error || step().outcome?.response.failure),
                                    'text-accent': step().state === State.Sending,
                                    'text-faint': step().state === QUEUED || step().state === State.NotRun,
                                }]}>
                                    {status(step())}
                                </TableCell>
                                <TableCell class={[cell, 'text-right type-code-sm text-muted']}>
                                    {ended() && step().outcome?.response.status ? formatTime(step().outcome!.response.duration) : '—'}
                                </TableCell>
                                <TableCell class={[cell, 'text-right type-code-sm']}>
                                    <Show when={ended() && tests().total} fallback={<span class="text-faint">—</span>}>
                                        <StatusText variant={countVariant(tests())}>
                                            {tests().passed}/{tests().total}
                                        </StatusText>
                                    </Show>
                                </TableCell>
                            </TableRow>
                        );
                    }}
                </For>
            </tbody>
        </Table>
    );
}
