import {createEffect, createSignal, For, Show} from "solid-js";
import {Bar, Button, Card, Dropdown, ErrorText, Field, Icon, IconBadge, IconName, Input, Panel, StatusIcon, Switch, Text} from "../design-system";
import {environmentChanges, environments, isProtected} from "../environments/environments";
import {Key} from "../shell/shortcuts";
import {keptRunChanges} from "./keptRuns";
import {checkAll, checkRun, MAX_SENDS, type RunCheck, type Runner, runnerName, setRunOption, startRun} from "./runner";
import {RunList} from "./RunList";
import {RunService} from "../../bindings/wayfare/internal/services/runs";
import type {Run} from "../../bindings/wayfare/internal/store/runs";
import {clock, dayOf, plural} from "../lib/format";
import {MAIN_COLUMN, PAGE_BODY} from "./layout";

const NO_ENVIRONMENT = 'No environment';



function RunSettings(props: {runner: Runner}) {
    const r = () => props.runner;
    const environmentName = () => environments().find((e) => e.id === r().environment)?.name ?? NO_ENVIRONMENT;
    const number = (text: string, min: number, max: number, fallback: number) => {
        const n = Math.trunc(Number(text));
        return Number.isFinite(n) && text.trim() !== '' ? Math.min(max, Math.max(min, n)) : fallback;
    };
    const toggles = [
        {key: 'stopOnFailure', label: 'Stop on first failure', on: 'Requests after a failure are not sent', off: 'Keeps going, so one run shows every failure'},
        {key: 'keepVariables', label: 'Keep variable values', on: 'What scripts set is saved after the run', off: 'Later requests see what scripts set; nothing is saved'},
        {key: 'keepResponses', label: 'Keep responses', on: 'Bodies and headers are kept to look at afterwards', off: 'Only status, time and size are kept'},
    ] as const;

    return (
        <div class="flex flex-col gap-4 p-4">
            <div class="grid grid-cols-3 gap-3">
                <Field label="Environment">
                    <Dropdown
                        label="Environment"
                        value={environmentName()}
                        options={[{value: NO_ENVIRONMENT}, ...environments().map((e) => ({value: e.name}))]}
                        onChange={(name) => setRunOption(r().id, 'environment', environments().find((e) => e.name === name)?.id ?? '')}
                    />
                </Field>
                <Field label="Iterations">
                    <Input
                        type="number"
                        min="1"
                        max="1000"
                        value={String(r().iterations)}
                        onChange={(e) => {
                            const n = number(e.currentTarget.value, 1, 1000, r().iterations);
                            e.currentTarget.value = String(n);
                            setRunOption(r().id, 'iterations', n);
                        }}
                    />
                </Field>
                <Field label="Delay (ms)">
                    <Input
                        type="number"
                        min="0"
                        step="50"
                        value={String(r().delay)}
                        onChange={(e) => {
                            const n = number(e.currentTarget.value, 0, 3_600_000, r().delay);
                            e.currentTarget.value = String(n);
                            setRunOption(r().id, 'delay', n);
                        }}
                    />
                </Field>
            </div>
            <Bar edge="top" class="flex flex-col gap-3 pt-4">
                <For each={toggles}>
                    {(toggle) => (
                        <label class="flex cursor-pointer items-start gap-3">
                            <Switch class="mt-px flex-none" checked={r()[toggle.key]} onChange={(e) => setRunOption(r().id, toggle.key, e.currentTarget.checked)}/>
                            <span class="flex flex-col">
                                <span>{toggle.label}</span>
                                <Text variant="small" tone="faint">{r()[toggle.key] ? toggle.on : toggle.off}</Text>
                            </span>
                        </label>
                    )}
                </For>
            </Bar>
        </div>
    );
}

/** The checks shown before a run: a tick, or a warning to read before starting. */
function BeforeYouRun(props: {check: RunCheck; foldable: boolean; size: 'fill' | 'part'}) {
    const warnings = () => props.check.findings.filter((f) => !f.ok).length;
    return (
        <Panel
            id="run-checks"
            title="Before you run"
            size={props.size}
            foldable={props.foldable}
            actions={<Text variant="small" tone={warnings() ? 'warning' : 'faint'}>{warnings() ? plural(warnings(), 'warning') : 'No warnings'}</Text>}
        >
                <ul class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-3">
                    <For each={props.check.findings} keyed={false}>
                        {(finding) => (
                            <li class="flex items-start gap-2">
                                <span class="mt-0.5 flex"><StatusIcon variant={finding().ok ? 'success' : 'warning'} label={finding().ok ? 'Fine' : 'Warning'}/></span>
                                <Text tone={finding().ok ? 'muted' : 'default'} select>{finding().text}</Text>
                            </li>
                        )}
                    </For>
                </ul>
                <Bar edge="top" class="px-4 py-2">
                    <Text as="p" variant="small" tone="faint">Read from the requests and the text of their scripts, so a name built while the script runs is not seen.</Text>
                </Bar>
        </Panel>
    );
}

/** The first screen of a runner tab: what to send, and how. */
export function RunSetup(props: {runner: Runner}) {
    const checked = () => props.runner.rows.filter((row) => row.on);
    const tests = () => checked().reduce((sum, row) => sum + row.tests, 0);
    const sends = () => checked().length * props.runner.iterations;
    const tooMany = () => sends() > MAX_SENDS;
    const times = () => (props.runner.iterations === 1 ? 'once' : `${props.runner.iterations} times`);
    const environmentName = () => environments().find((e) => e.id === props.runner.environment)?.name;
    const [check, setCheck] = createSignal<RunCheck>();
    // the newest kept run of this folder, or of the whole collection
    const [last, setLast] = createSignal<Run>();
    createEffect(
        () => [props.runner.collection, props.runner.folder, keptRunChanges()] as const,
        ([collection, folder]) => {
            let stale = false;
            RunService.Runs(collection).then(
                (runs) => { if (!stale) setLast((runs ?? []).find((run) => run.folder === folder)); },
                () => { if (!stale) setLast(undefined); },
            );
            return () => { stale = true; };
        },
    );
    const checksShown = () => !!check()?.findings.length;
    // folded, the list gives its room to the checks
    const [requestsOpen, setRequestsOpen] = createSignal(true);
    createEffect(
        () => [props.runner.rows.map((row) => `${row.path}:${row.on}`).join('\n'), props.runner.environment, environmentChanges()] as const,
        () => {
            let stale = false;
            checkRun(props.runner).then((found) => { if (!stale) setCheck(found); }, () => { if (!stale) setCheck(undefined); });
            return () => { stale = true; };
        },
    );

    return (
        <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-auto px-2 pt-2 pb-2">
            <div class="flex min-w-0 items-center gap-3 px-1 py-1">
                <IconBadge tone="neutral" size="md">
                    <Icon name={props.runner.folder ? IconName.Folder : IconName.Library} size="lg"/>
                </IconBadge>
                <div class="min-w-0">
                    <Text as="h1" variant="subtitle" class="truncate">{runnerName(props.runner)}</Text>
                    <Text as="div" variant="small" tone="muted" class="flex min-w-0 items-center gap-1">
                        <Show when={last()} fallback={<Text tone="faint" class="truncate">Not run yet</Text>}>
                            {(run) => (
                                <>
                                    <StatusIcon variant={run().summary.failed || run().summary.stopped ? 'danger' : 'success'}/>
                                    <span class="truncate">
                                        Last run #{run().number}{' '}
                                        {run().summary.failed ? `${run().summary.failed} of ${run().steps?.length ?? 0} failed` : run().summary.stopped ? 'was stopped' : 'passed'}
                                        <Text tone="faint"> · {dayOf(run().at)}, {clock(run().at)}</Text>
                                    </span>
                                </>
                            )}
                        </Show>
                    </Text>
                </div>
            </div>
            <div class={PAGE_BODY}>
                <div class={[MAIN_COLUMN, 'flex flex-[999_1_420px] flex-col gap-2']}>
                    <Panel
                        id="run-requests"
                        title="Requests"
                        size="fill"
                        foldable={checksShown()}
                        onToggle={setRequestsOpen}
                        actions={
                            <>
                                <Text variant="small" tone="faint">{checked().length} of {props.runner.rows.length} checked · {plural(tests(), 'test')}</Text>
                                <Show when={props.runner.rows.length}>
                                    <Button variant="ghost" size="sm" class="ml-auto" onClick={() => checkAll(props.runner.id, !checked().length)}>
                                        {checked().length ? 'Uncheck all' : 'Check all'}
                                    </Button>
                                </Show>
                            </>
                        }
                    >
                        <Show when={props.runner.rows.length} fallback={<Text as="p" tone="muted" class="px-4 py-6">No requests in this {props.runner.folder ? 'folder' : 'collection'}.</Text>}>
                            <div class="min-h-0 flex-1 overflow-y-auto" data-scrolls>
                                <RunList runner={props.runner} check={check()}/>
                            </div>
                            <Bar edge="top" class="px-4 py-2">
                                <Text as="p" variant="small" tone="faint">Drag to reorder, or Alt ↑ ↓ on a checkbox. Runs top to bottom.</Text>
                            </Bar>
                        </Show>
                    </Panel>
                    <Show when={checksShown()}>
                        <BeforeYouRun check={check()!} foldable size={requestsOpen() ? 'part' : 'fill'}/>
                    </Show>
                </div>
                <Card as="aside" class="flex min-h-0 min-w-75 flex-[1_1_340px] flex-col overflow-y-auto" aria-labelledby="run-settings">
                    <Bar edge="bottom" class="px-4 py-3"><Text as="h2" id="run-settings" variant="subtitle">Run settings</Text></Bar>
                    <RunSettings runner={props.runner}/>
                    {/* the card's own ground, so the settings scroll under it */}
                    <Bar edge="top" surface="surface" class="mt-auto flex flex-wrap items-center gap-3 px-4 py-3">
                        <div class="min-w-0 flex-1">
                            <Text as="div" variant="strong">{plural(sends(), 'send')} · {plural(tests() * props.runner.iterations, 'assertion')}</Text>
                            <Text as="div" variant="small" tone="faint">{plural(checked().length, 'request')}, {times()}{environmentName() ? `, on ${environmentName()}${isProtected(props.runner.environment) ? ' (protected)' : ''}` : ', with no environment'}</Text>
                            <Show when={tooMany()}>
                                <ErrorText>A run can send at most {MAX_SENDS.toLocaleString('en-US')} requests. Check fewer requests or lower the iterations.</ErrorText>
                            </Show>
                        </div>
                        <Button variant={isProtected(props.runner.environment) ? 'alert' : 'primary'} disabled={!checked().length || tooMany()} title={`Start run (${Key.Send})`} onClick={() => void startRun(props.runner.id)}>
                            <span class="flex items-center gap-2">
                                <Icon name={IconName.Play} size="sm"/>
                                Start run
                            </span>
                        </Button>
                    </Bar>
                </Card>
            </div>
        </div>
    );
}
