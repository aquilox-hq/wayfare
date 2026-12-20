import {createEffect, For, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {MethodTag, StatusText, Table, TableCell, TableHeading, TableRow, TableRowHeading, Text, TextButton, type TextTone} from "../design-system";
import {formatTime} from "../lib/format";
import {countVariant, testCount} from "./results";
import {RowGap} from "./RowGap";
import {createRows} from "./rows";
import {QUEUED, type Runner, type RunStepView} from "./runner";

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

/** The colour of a step's status column: a failure to send, the one going out, or one not sent. */
function statusTone(step: RunStepView): TextTone | undefined {
    if (step.state === State.Failed && (step.error || step.outcome?.response.failure)) return 'danger';
    if (step.state === State.Sending) return 'accent';
    if (step.state === QUEUED || step.state === State.NotRun) return 'faint';
    return undefined;
}

/** Every step of a run, in the order sent, following the one going out. */
export function RunLog(props: {runner: Runner; onSelect?: (step: number) => void}) {
    const items = () => props.runner.ran.length;
    const rows = createRows(() => props.runner.steps.length, () => props.runner.selected ?? -1);
    // the log follows the request going out, unless it is being read
    let reading = false;
    createEffect(
        // the sizes too: a log just shown has not measured its own yet
        () => [props.runner.steps.findIndex((s) => s.state === State.Sending), ...rows.sizes()] as const,
        ([at, view]) => {
            if (at >= 0 && view > 0 && !reading) rows.reveal(at);
        },
    );

    return (
        <div
            ref={rows.attach}
            class="min-h-0 flex-1 overflow-auto"
            // while the pointer is on it, someone is reading: it stops following
            onPointerEnter={() => { reading = true; }}
            onPointerLeave={() => { reading = false; }}
        >
            <Table variant="lined" rowCount={props.runner.steps.length + 1}>
                <thead>
                    <tr aria-rowindex="1">
                        <TableHeading sticky class="w-12">#</TableHeading>
                        <TableHeading sticky>Request</TableHeading>
                        <TableHeading sticky class="w-[28%]">Status</TableHeading>
                        <TableHeading sticky class="w-24 text-right">Time</TableHeading>
                        <TableHeading sticky class="w-24 text-right">Tests</TableHeading>
                    </tr>
                </thead>
                <tbody>
                    <For each={rows.drawn()}>
                        {(n, at) => {
                            const step = () => props.runner.steps[n];
                            const row = () => props.runner.ran[n % items()];
                            const tests = () => testCount(step());
                            const ended = () => step().state === State.Passed || step().state === State.Failed;
                            return (
                                <>
                                    <RowGap height={rows.gapBefore(at())}/>
                                    {/* a finished row is picked by a click anywhere on it; its button, which the click also reaches, is there for the keys */}
                                    <TableRow
                                        aria-rowindex={n + 2}
                                        mark={step().state === State.Failed ? 'failed' : step().state === State.Sending ? 'sending' : undefined}
                                        pickable={ended() && !!props.onSelect}
                                        picked={props.runner.selected === n}
                                        onClick={() => { if (ended()) props.onSelect?.(n); }}
                                    >
                                        <TableCell variant="code-sm" tone="faint">
                                            {props.runner.iterations > 1 ? `${Math.floor(n / items()) + 1}.${(n % items()) + 1}` : n + 1}
                                        </TableCell>
                                        <TableRowHeading>
                                            <TextButton
                                                class="flex w-full items-center gap-2"
                                                // a finished row can be looked at while the run goes on
                                                disabled={!ended() || !props.onSelect}
                                                aria-pressed={props.runner.selected === n ? 'true' : 'false'}
                                            >
                                                <MethodTag method={row().method} width="md"/>
                                                <Text tone={ended() ? undefined : 'muted'} class="truncate">{row().name}</Text>
                                            </TextButton>
                                        </TableRowHeading>
                                        <TableCell tone={statusTone(step())} class="truncate">
                                            {status(step())}
                                        </TableCell>
                                        <TableCell variant="code-sm" tone="muted" class="text-right">
                                            {ended() && step().outcome?.response.status ? formatTime(step().outcome!.response.duration) : '—'}
                                        </TableCell>
                                        <TableCell variant="code-sm" class="text-right">
                                            <Show when={ended() && tests().total} fallback={<Text tone="faint">—</Text>}>
                                                <StatusText variant={countVariant(tests())}>
                                                    {tests().passed}/{tests().total}
                                                </StatusText>
                                            </Show>
                                        </TableCell>
                                    </TableRow>
                                </>
                            );
                        }}
                    </For>
                    <RowGap height={rows.gapAfter()}/>
                </tbody>
            </Table>
        </div>
    );
}
