import {createEffect, createMemo, createSignal, For, onSettled, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {Bar, Button, Card, Divided, Icon, IconName, MethodTag, Panel, Stat, StatusDot, StatusIcon, Text, type TextTone, TrackSegment, type TrackTone} from "../design-system";
import {environments} from "../environments/environments";
import {formatTime} from "../lib/format";
import {progressCell, progressGrid} from "../lib/progressGrid";
import {Key} from "../shell/shortcuts";
import {setBefore, testCount, whyFailed} from "./results";
import {pauseRun, QUEUED, resumeRun, type Runner, runnerName, selectStep, sentBody, stopRun} from "./runner";
import {RunDetail} from "./RunDetail";
import {RunLog} from "./RunLog";
import {SentBody} from "./SentBody";
import {MAIN_COLUMN} from "./layout";

// Above this many requests in a row the bar has no room for a name under each.
const NAMED_SEGMENTS = 8;
const TICK = 100; // ms between updates of the elapsed time
const VARIABLE = /\{\{\s*([^{}]+?)\s*\}\}/g;

const segment: Record<State, TrackTone> = {
    [QUEUED]: 'empty',
    [State.Sending]: 'accent',
    [State.Passed]: 'success',
    [State.Failed]: 'danger',
    [State.NotRun]: 'skipped',
};

/** The colour of a request's name under its column: as its segment says, in words. */
const nameTone: Record<State, TextTone | undefined> = {
    [QUEUED]: 'faint',
    [State.Sending]: 'default',
    [State.Passed]: undefined,
    [State.Failed]: 'danger',
    [State.NotRun]: 'faint',
};

/**
 * One segment for each step, in its state's colour: a row for each iteration, so the
 * same request is stacked down a column (lib/progressGrid). With one short row per
 * iteration, the requests' names go under the columns.
 */
function ProgressBar(props: {runner: Runner}) {
    const count = (state: State) => props.runner.steps.filter((s) => s.state === state).length;
    const said = () => `${props.runner.steps.length} requests: ${count(State.Passed)} passed, ${count(State.Failed)} failed, ${count(State.Sending)} in progress, ${count(QUEUED)} queued`;
    const grid = createMemo(() => {
        const requests = props.runner.ran.length;
        return progressGrid(requests, Math.ceil(props.runner.steps.length / Math.max(1, requests)));
    });
    const columns = () => ({'grid-template-columns': `repeat(${grid().columns}, minmax(0, 1fr))`});
    const named = () => grid().height === 1 && grid().across === 1 && grid().requests <= NAMED_SEGMENTS;
    // the state of a column's request in the iteration going out, or the last one
    const current = (column: number) => {
        const steps = props.runner.steps;
        const sending = steps.findIndex((s) => s.state === State.Sending);
        const done = steps.findLastIndex((s) => s.state !== QUEUED);
        const iteration = Math.floor(Math.max(0, sending >= 0 ? sending : done) / grid().requests);
        return steps[iteration * grid().requests + column]?.state ?? QUEUED;
    };
    return (
        <div class="flex flex-col gap-2" role="img" aria-label={said()}>
            <div class="grid gap-1" style={columns()}>
                <For each={props.runner.steps} keyed={false}>
                    {(step, n) => {
                        const cell = () => progressCell(grid(), n);
                        return (
                            <TrackSegment
                                tone={segment[step().state]}
                                // stacked rows are thinner, so several fit in the height of one
                                thin={grid().rows > 1}
                                // more space between iterations, where one is more than a row or shares one
                                class={{'mt-1': cell().iterationTop, 'ml-1': cell().iterationLeft}}
                                style={{'grid-row': `${cell().row}`, 'grid-column': `${cell().column}`}}
                            />
                        );
                    }}
                </For>
            </div>
            <Show when={named()}>
                <Text as="div" variant="small" tone="muted" class="grid gap-1" style={columns()} aria-hidden="true">
                    <For each={props.runner.ran} keyed={false}>
                        {(request, n) => <Text tone={nameTone[current(n)]} class="min-w-0 truncate">{request().name}</Text>}
                    </For>
                </Text>
            </Show>
        </div>
    );
}

/** The request going out: where to, what it carries, and where its variables came from. */
function NowSending(props: {runner: Runner; at: number; foldable: boolean}) {
    const step = () => props.runner.steps[props.at];
    const index = () => props.at % props.runner.ran.length;
    const row = () => props.runner.ran[index()];
    const body = () => sentBody(props.runner.id, index());
    const sources = createMemo(() => {
        const by = setBefore(props.runner, props.at);
        const used = new Set([...`${row().url}\n${body()}`.matchAll(VARIABLE)].map((m) => m[1]));
        return [...used].filter((name) => by.has(name)).map((name) => {
            const n = by.get(name)!;
            return {name, by: props.runner.ran[n % props.runner.ran.length].name, n: n + 1};
        });
    });

    return (
        <Panel
            id="now-sending"
            title="Now sending"
            heading="label"
            // with a body, it takes the height left in the side
            size={body().trim() ? 'fill' : 'auto'}
            foldable={props.foldable}
            actions={<Text variant="code-sm" tone="accent" class="ml-auto">{props.runner.paused ? 'paused after this' : `request ${props.at + 1}`}</Text>}
        >
            <div class="flex min-h-0 flex-1 flex-col gap-3 p-4">
                <div class="flex min-w-0 items-center gap-2">
                    <MethodTag method={row().method}/>
                    <Text variant="strong" class="truncate">{row().name}</Text>
                </div>
                <Card surface="field" class="overflow-x-auto px-3 py-2 whitespace-nowrap">
                    <Text variant="code-sm" select>{step().url ?? row().url}</Text>
                </Card>
                <For each={sources()}>
                    {(source) => (
                        <Text as="div" variant="small" tone="muted" class="flex items-start gap-2">
                            <StatusIcon variant="success"/>
                            <span><Text variant="code-sm" tone="default">{source.name}</Text>, set by {source.by} ({source.n})</span>
                        </Text>
                    )}
                </For>
                <SentBody id={props.runner.id} index={index()}/>
            </div>
        </Panel>
    );
}

/** Every step that has failed so far, the first at the top, for a look while the run goes on. */
function Failures(props: {runner: Runner; at: number[]; foldable: boolean}) {
    return (
        <Panel
            id="failures"
            title="Failures"
            heading="label"
            size="fill"
            foldable={props.foldable}
            actions={<Text variant="code-sm" tone="danger" class="ml-auto">{props.at.length} failed</Text>}
        >
            <Divided as="ul" class="flex min-h-0 flex-1 flex-col overflow-y-auto">
                <For each={props.at}>
                    {(at) => {
                        const why = () => whyFailed(props.runner.steps[at]);
                        return (
                            <li class="flex items-start gap-2 px-4 py-3">
                                <span class="mt-0.5"><StatusIcon variant="danger"/></span>
                                <div class="flex min-w-0 flex-1 flex-col">
                                    <span class="truncate">{props.runner.ran[at % props.runner.ran.length].name}</span>
                                    <Text variant="small" tone="danger">{why().title}</Text>
                                    <Show when={why().detail}>
                                        <Text variant="code-sm" tone="muted" select class="break-words">{why().detail}</Text>
                                    </Show>
                                </div>
                                <Button variant="link" regular class="flex-none" onClick={() => selectStep(props.runner.id, at)}>Inspect</Button>
                            </li>
                        );
                    }}
                </For>
            </Divided>
        </Panel>
    );
}

/** A run going on: how far it has got, the steps so far, and what is going out now. */
export function RunLive(props: {runner: Runner}) {
    const [now, setNow] = createSignal(Date.now());
    onSettled(() => {
        const timer = setInterval(() => setNow(Date.now()), TICK);
        return () => clearInterval(timer);
    });

    const steps = () => props.runner.steps;
    const count = (state: State) => steps().filter((s) => s.state === state).length;
    const sending = () => steps().findIndex((s) => s.state === State.Sending);
    const failed = createMemo(() => steps().flatMap((s, n) => (s.state === State.Failed ? [n] : [])));
    const position = () => (sending() >= 0 ? sending() : count(State.Passed) + count(State.Failed)) + 1;
    const assertions = createMemo(() => steps().reduce((sum, step) => {
        const t = testCount(step);
        return {passed: sum.passed + t.passed, total: sum.total + t.total};
    }, {passed: 0, total: 0}));
    // the log follows the request going out, unless it is being read
    let log!: HTMLDivElement;
    let reading = false;
    createEffect(sending, (at) => {
        if (at < 0 || reading) return;
        const row = log.querySelectorAll('tbody tr')[at] as HTMLElement | undefined;
        const head = log.querySelector('thead')?.offsetHeight ?? 0;
        if (!row) return;
        if (row.offsetTop - head < log.scrollTop) log.scrollTop = row.offsetTop - head;
        else if (row.offsetTop + row.offsetHeight > log.scrollTop + log.clientHeight) log.scrollTop = row.offsetTop + row.offsetHeight - log.clientHeight;
    });
    const detailShown = () => props.runner.selected !== undefined && !!props.runner.steps[props.runner.selected];
    // how many panels share the side: each folds once there is more than one
    const asideCount = () => [detailShown(), sending() >= 0, failed().length > 0].filter(Boolean).length;
    const environment = () => environments().find((e) => e.id === props.runner.environment)?.name ?? 'No environment';

    return (
        <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-auto px-2 pt-2 pb-2">
            <div class="flex flex-wrap items-end gap-3">
                <div class="min-w-0 flex-1" role="status">
                    <Text as="div" variant="label" tone="accent" class="flex items-center gap-2">
                        <StatusDot variant="accent" size="md"/>
                        {props.runner.paused ? 'Paused' : 'Running'}
                    </Text>
                    <Text as="h1" variant="title">{runnerName(props.runner)} — request {Math.min(position(), steps().length)} of {steps().length}</Text>
                    <Text as="p" tone="muted">
                        {environment()} · {props.runner.keepVariables ? 'what scripts set is kept' : 'what scripts set is kept for this run only'}
                    </Text>
                </div>
                <Button variant="outline" onClick={() => (props.runner.paused ? resumeRun : pauseRun)(props.runner.id)}>
                    {props.runner.paused ? 'Resume' : 'Pause'}
                </Button>
                <Button variant="danger" title={`Stop run (${Key.Send})`} onClick={() => stopRun(props.runner.id)}>
                    <span class="flex items-center gap-2">
                        <Icon name={IconName.Stop} size="sm"/>
                        Stop run
                    </span>
                </Button>
            </div>

            <Card as="section" class="flex flex-col gap-4 p-4" aria-label="Progress">
                <ProgressBar runner={props.runner}/>
                <Bar edge="top" class="flex flex-wrap gap-x-8 gap-y-3 pt-3">
                    <Stat label="Passed" value={<Text tone={count(State.Passed) > 0 ? 'success' : undefined}>{count(State.Passed)}</Text>}/>
                    <Stat label="Failed" value={<Text tone={count(State.Failed) > 0 ? 'danger' : undefined}>{count(State.Failed)}</Text>}/>
                    <Stat label="Remaining" value={count(QUEUED) + count(State.Sending)}/>
                    <Stat label="Assertions" value={assertions().passed} unit={`/ ${assertions().total} passed`}/>
                    <Stat label="Elapsed" value={formatTime(now() - (props.runner.started ?? now()))} mono/>
                </Bar>
            </Card>

            <div class="flex min-h-80 flex-1 gap-2">
                <Card as="section" class={[MAIN_COLUMN, 'flex flex-[999_1_480px] flex-col overflow-hidden']} aria-labelledby="live-log">
                    <Bar edge="bottom" class="flex flex-wrap items-center gap-x-3 px-4 py-3">
                        <Text as="h2" id="live-log" variant="subtitle">Live log</Text>
                        <Text variant="small" tone="faint">Pick a finished request to look at it while the run goes on</Text>
                    </Bar>
                    <div
                        ref={log}
                        class="min-h-0 flex-1 overflow-auto"
                        // while the pointer is on it, someone is reading: it stops following
                        onPointerEnter={() => { reading = true; }}
                        onPointerLeave={() => { reading = false; }}
                    >
                        <RunLog runner={props.runner} onSelect={(n) => selectStep(props.runner.id, n)}/>
                    </div>
                </Card>
                <aside class="flex min-h-0 min-w-75 flex-[1_1_320px] flex-col gap-2 overflow-y-auto" aria-label="Details">
                    <Show when={props.runner.selected !== undefined && props.runner.steps[props.runner.selected]}>
                        <RunDetail runner={props.runner} at={props.runner.selected!} onClose={() => selectStep(props.runner.id, undefined)}/>
                    </Show>
                    <Show when={sending() >= 0}>
                        <NowSending runner={props.runner} at={sending()} foldable={asideCount() > 1}/>
                    </Show>
                    <Show when={failed().length}>
                        <Failures runner={props.runner} at={failed()} foldable={asideCount() > 1}/>
                    </Show>
                </aside>
            </div>
        </div>
    );
}
