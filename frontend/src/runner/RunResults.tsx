import {createMemo, createSignal, For, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {Button, Card, Icon, IconBadge, IconName, MethodTag, Panel, Segmented, Stat, StatusIcon, StatusText, Table, TableCell, TableHeading, TableRow, TableRowHeading, Text, TextButton, Track, TrackFill} from "../design-system";
import {environments, isProtected} from "../environments/environments";
import {clock, dayOf, formatTime, plural} from "../lib/format";
import {countText} from "../lib/tests";
import {Key} from "../shell/shortcuts";
import {stepTestsStatus, testCount, whyFailed} from "./results";
import {RowGap} from "./RowGap";
import {createRows} from "./rows";
import {canRunAgain, editRun, failedToRerun, runAgain, type Runner, runnerName, type RunStepView, selectStep} from "./runner";
import {RunDetail} from "./RunDetail";
import {MAIN_COLUMN, PAGE_BODY, SIDE_BY_SIDE, SIDE_COLUMN} from "./layout";

enum Filter {
    All = 'All',
    Failed = 'Failed',
    Passed = 'Passed',
}


const timeOf = (step: RunStepView) => (step.outcome?.response.status ? step.outcome.response.duration : undefined);

/** How a run ended, in a line: what failed, or that all passed, or that it was stopped. */
function Banner(props: {runner: Runner}) {
    const r = () => props.runner;
    const total = () => r().steps.length;
    const failed = () => r().summary?.failed ?? 0;
    const ended = () => (r().summary?.passed ?? 0) + failed();
    const failing = () => failedToRerun(r());
    const runVariant = () => (isProtected(r().environment) ? 'alert' : 'primary');
    const variant = () => (r().error || failed() ? 'danger' : r().summary?.stopped ? 'neutral' : 'success');
    const title = () => {
        if (r().error) return 'The run could not start';
        if (failed()) return `${failed()} of ${plural(total(), 'request')} failed`;
        if (r().summary?.stopped) return `Stopped after ${ended()} of ${plural(total(), 'request')}`;
        return `All ${plural(total(), 'request')} passed`;
    };
    // a run from Test history says its environment's name, which may be gone since
    const environment = () => (r().kept ? r().kept!.environment : environments().find((e) => e.id === r().environment)?.name) || 'No environment';
    const when = () => (r().kept ? `${dayOf(r().started!)}, ${clock(r().started!)}` : `finished ${clock(r().ended ?? Date.now(), true)}`);

    return (
        <Card class="flex flex-wrap items-center gap-3 px-4 py-3" role="status">
            <IconBadge tone={variant()} size="md" round>
                {/* stopped: the stop button's square */}
                <Show when={variant() !== 'neutral'} fallback={<Icon name={IconName.Stop} size="xs"/>}>
                    <StatusIcon variant={variant() === 'danger' ? 'danger' : 'success'}/>
                </Show>
            </IconBadge>
            <div class="min-w-60 flex-1">
                <Text as="h1" variant="title">{title()}</Text>
                <Text as="p" variant="small" tone="muted">
                    <Show when={r().error} fallback={<>{runnerName(r())} · {environment()} · {formatTime(r().summary?.millis ?? 0)} · {when()}</>}>
                        <Text tone="danger" select>{r().error}</Text>
                    </Show>
                </Text>
                <Show when={r().problem}>
                    <Text as="p" variant="small" tone="warning" select>Not kept in Test history: {r().problem}</Text>
                </Show>
            </div>
            <Button variant="outline" onClick={() => editRun(r().id)}>Edit &amp; run again</Button>
            <Show when={canRunAgain(r())}>
                <Button variant={runVariant()} title={`${failing().length ? 'Re-run failed' : 'Run again'} (${Key.Send})`} onClick={() => runAgain(r().id)}>
                    {failing().length ? `Re-run ${failing().length} failed` : 'Run again'}
                </Button>
            </Show>
        </Card>
    );
}

/** The figures of a run: assertions, requests, total time and the slowest. */
function Figures(props: {runner: Runner}) {
    const steps = () => props.runner.steps;
    const assertions = createMemo(() => steps().reduce((sum, step) => {
        const t = testCount(step);
        return {passed: sum.passed + t.passed, total: sum.total + t.total};
    }, {passed: 0, total: 0}));
    const answered = () => steps().filter((s) => timeOf(s) !== undefined);
    const errors = () => answered().filter((s) => s.outcome!.response.status >= 400).length;
    const slowest = createMemo(() => {
        let at = -1;
        steps().forEach((s, n) => { if ((timeOf(s) ?? -1) > (at < 0 ? -1 : timeOf(steps()[at])!)) at = n; });
        return at;
    });
    const tile = 'min-w-38 flex-1 px-4 py-3';

    return (
        <div class="flex flex-wrap gap-2">
            <Card class={tile}>
                <Stat label="Assertions" value={assertions().passed} unit={`/ ${assertions().total} passed`}/>
                <Show when={assertions().total}>
                    <Track size="sm" danger class="mt-2">
                        <TrackFill tone="success" style={{width: `${(assertions().passed / assertions().total) * 100}%`}}/>
                    </Track>
                </Show>
            </Card>
            <Card class={tile}>
                <Stat
                    label="Requests"
                    value={props.runner.summary?.passed ?? 0}
                    unit={`/ ${steps().length} passed`}
                    note={!answered().length ? 'None got a response' : errors() ? `${plural(errors(), 'response')} 4xx or 5xx` : `All ${answered().length} answered 2xx or 3xx`}
                />
            </Card>
            <Card class={tile}>
                <Stat label="Total time" value={formatTime(props.runner.summary?.millis ?? 0)} mono note={answered().length ? `Avg ${formatTime(answered().reduce((sum, s) => sum + timeOf(s)!, 0) / answered().length)} per request` : undefined}/>
            </Card>
            <Card class={tile}>
                <Show when={slowest() >= 0} fallback={<Stat label="Slowest" value="—"/>}>
                    <Stat label="Slowest" value={formatTime(timeOf(steps()[slowest()])!)} mono note={props.runner.ran[slowest() % props.runner.ran.length].name}/>
                </Show>
            </Card>
        </div>
    );
}

/** The steps in run order, filtered, each with a bar for its time; a row picks the step to look at. */
function ResultTable(props: {runner: Runner; selected: number; foldable: boolean; onToggle: (open: boolean) => void}) {
    const [filter, setFilter] = createSignal(Filter.All);
    const items = () => props.runner.ran.length;
    const shown = createMemo(() => props.runner.steps.flatMap((step, n) => {
        const keep = filter() === Filter.All || (filter() === Filter.Failed ? step.state === State.Failed : step.state === State.Passed);
        return keep ? [n] : [];
    }));
    const longest = createMemo(() => Math.max(1, ...props.runner.steps.map((s) => timeOf(s) ?? 0)));
    let body!: HTMLTableSectionElement;
    // where the picked step is among those shown
    const picked = createMemo(() => shown().indexOf(props.selected));
    const rows = createRows(() => shown().length, picked);

    const choose = (n: number, focus: boolean) => {
        selectStep(props.runner.id, n);
        if (focus) requestAnimationFrame(() => body.querySelector<HTMLButtonElement>(`[data-step="${n}"]`)?.focus());
    };

    return (
        <Panel
            id="run-results"
            title="Requests, in run order"
            size="fill"
            foldable={props.foldable}
            onToggle={props.onToggle}
            actions={
                <span class="ml-auto">
                    <Segmented name={`run-filter-${props.runner.id}`} label="Show" value={filter()} options={[Filter.All, Filter.Failed, Filter.Passed]} grouped onChange={setFilter}/>
                </span>
            }
        >
            <div ref={rows.attach} class="min-h-0 flex-1 overflow-auto">
                <Table variant="lined" rowCount={shown().length + 1}>
                    <thead>
                        <tr aria-rowindex="1">
                            <TableHeading sticky class="w-12">#</TableHeading>
                            <TableHeading sticky>Request</TableHeading>
                            <TableHeading sticky class="w-[22%]">Status</TableHeading>
                            <TableHeading sticky class="w-[24%]">Time</TableHeading>
                            <TableHeading sticky class="w-20 text-right">Tests</TableHeading>
                        </tr>
                    </thead>
                    <tbody ref={body}>
                        <For each={rows.drawn()}>
                            {(place, at) => {
                                const n = () => shown()[place];
                                const step = () => props.runner.steps[n()];
                                const row = () => props.runner.ran[n() % items()];
                                const tests = () => testCount(step());
                                const time = () => timeOf(step());
                                const chosen = () => props.selected === n();
                                const slowest = () => time() !== undefined && time() === longest() && props.runner.steps.length > 1;
                                return (
                                    <>
                                        <RowGap height={rows.gapBefore(at())}/>
                                        {/* the whole row picks the step; its button, which a click on the row also reaches, is there for the keys */}
                                        <TableRow
                                            aria-rowindex={place + 2}
                                            mark={step().state === State.Failed ? 'failed' : undefined}
                                            pickable
                                            picked={chosen()}
                                            onClick={() => choose(n(), false)}
                                        >
                                            <TableCell variant="code-sm" tone="faint">
                                                {props.runner.iterations > 1 ? `${Math.floor(n() / items()) + 1}.${(n() % items()) + 1}` : n() + 1}
                                            </TableCell>
                                            <TableRowHeading>
                                                <TextButton
                                                    data-step={n()}
                                                    class="flex w-full items-center gap-2"
                                                    aria-pressed={chosen() ? 'true' : 'false'}
                                                    onKeyDown={(e) => {
                                                        const at = shown().indexOf(n());
                                                        const next = e.key === 'ArrowDown' ? shown()[at + 1] : e.key === 'ArrowUp' ? shown()[at - 1] : undefined;
                                                        if (next === undefined) return;
                                                        e.preventDefault();
                                                        choose(next, true);
                                                    }}
                                                >
                                                    <MethodTag method={row().method} width="md"/>
                                                    <Text variant={step().state === State.Failed ? 'strong' : undefined} class="truncate">{row().name}</Text>
                                                </TextButton>
                                            </TableRowHeading>
                                            <TableCell tone={step().outcome?.response.status ? 'default' : 'danger'} class="truncate">
                                                {step().outcome?.response.status ? step().outcome!.response.line : step().state === State.NotRun ? 'Not run' : whyFailed(step()).title}
                                            </TableCell>
                                            <TableCell>
                                                <Show when={time() !== undefined} fallback={<Text variant="code-sm" tone="faint">—</Text>}>
                                                    <span class="flex items-center gap-2">
                                                        <Track class="min-w-0 flex-1">
                                                            <TrackFill tone={slowest() ? 'warning' : 'neutral'} style={{width: `${(time()! / longest()) * 100}%`}}/>
                                                        </Track>
                                                        <Text variant="code-sm" tone={slowest() ? 'warning' : 'muted'} class="w-16 flex-none text-right">{formatTime(time()!)}</Text>
                                                    </span>
                                                </Show>
                                            </TableCell>
                                            <TableCell variant="code-sm" class="text-right">
                                                <Show when={tests().total ? stepTestsStatus(step()) : undefined} fallback={<Text tone="faint">—</Text>}>
                                                    {(status) => <StatusText variant={status().variant}>{countText(tests())}</StatusText>}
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
                <Show when={!shown().length}>
                    <Text as="p" tone="faint" class="px-4 py-5">No {filter().toLowerCase()} requests.</Text>
                </Show>
            </div>
        </Panel>
    );
}

type Failure = {n: number; name: string; title: string; detail?: string};

/** Every failed test of the run, or why a request failed without one. */
function failuresOf(runner: Runner): Failure[] {
    return runner.steps.flatMap((step, n) => {
        if (step.state !== State.Failed) return [];
        const name = runner.ran[n % runner.ran.length].name;
        const tests = [...(step.outcome?.pre?.tests ?? []), ...(step.outcome?.tests?.tests ?? [])].filter((t) => !t.passed && !t.skipped);
        return tests.length ? tests.map((t) => ({n, name, title: t.name, detail: t.error})) : [{n, name, ...whyFailed(step)}];
    });
}

function FailedTests(props: {runner: Runner; failures: Failure[]; size: 'fill' | 'part'}) {
    return (
        <Panel id="run-failures" title="Failed tests" heading="label" size={props.size} foldable>
            <ul class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-3">
                <For each={props.failures}>
                    {(f) => (
                        <li class="flex items-start gap-2">
                            <span class="mt-0.5"><StatusIcon variant="danger"/></span>
                            <TextButton onClick={() => selectStep(props.runner.id, f.n)}>
                                <span><Text variant="strong">{f.name}</Text> — {f.title}</span>
                                <Show when={f.detail}>
                                    <Text variant="code-sm" tone="muted" select class="block break-words">{f.detail}</Text>
                                </Show>
                            </TextButton>
                        </li>
                    )}
                </For>
            </ul>
        </Panel>
    );
}

/** A run that has ended: how it went, each request, and the one picked looked at closely. */
export function RunResults(props: {runner: Runner}) {
    // the one picked, else the first failure, else the first; a memo, as every row
    // of the table asks, and finding the first failure reads every step
    const selected = createMemo(() => props.runner.selected ?? Math.max(0, props.runner.steps.findIndex((s) => s.state === State.Failed)));
    const failures = createMemo(() => failuresOf(props.runner));
    // folded, the table gives its room to the failed tests
    const [tableOpen, setTableOpen] = createSignal(true);

    return (
        <div class="@container flex min-h-0 flex-1 flex-col gap-2 overflow-auto px-2 pt-2 pb-2">
            <Banner runner={props.runner}/>
            <Show when={props.runner.steps.length}>
                <Figures runner={props.runner}/>
                <div class={[PAGE_BODY, SIDE_BY_SIDE]}>
                    <div class={[MAIN_COLUMN, SIDE_COLUMN, 'flex flex-[999_1_480px] flex-col gap-2']}>
                        <ResultTable runner={props.runner} selected={selected()} foldable={failures().length > 0} onToggle={setTableOpen}/>
                        <Show when={failures().length}>
                            <FailedTests runner={props.runner} failures={failures()} size={tableOpen() ? 'part' : 'fill'}/>
                        </Show>
                    </div>
                    <aside class={[SIDE_COLUMN, 'flex min-h-0 min-w-75 flex-[1_1_360px] flex-col']} aria-label="Selected request">
                        <RunDetail runner={props.runner} at={selected()}/>
                    </aside>
                </div>
            </Show>
        </div>
    );
}
