// The runner tabs: a folder's or a collection's saved requests, sent one after
// another by Go (RunService), each step pushed back as an event.
import {sendOptions, stoppedBeforeSending} from "../request/outgoing";
import {CancelError, Events, type CancellablePromise} from "@wailsio/runtime";
import type {Finished, RunItem} from "../../bindings/wayfare/internal/services/runs";
import {createEffect, createRoot, createStore} from "solid-js";
import {RunService} from "../../bindings/wayfare/internal/services/runs";
import {RunStep} from "../../bindings/events";
import {State, type Finding, type Outcome, type Summary, type Uses} from "../../bindings/wayfare/internal/core/runner";
import type {Response} from "../../bindings/wayfare/internal/core/engine";
import type {Result} from "../../bindings/wayfare/internal/core/script";
import type {Run} from "../../bindings/wayfare/internal/store/runs";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";
import {currentCollection, library} from "../collections/collections";
import {failed} from "../dialogs/dialogs";
import type {Method} from "../lib/method";
import {environments, refreshEnvironments} from "../environments/environments";
import {record} from "../history/history";
import {settings} from "../settings/settings";
import {forRun, showRunner, state} from "../request/store";
import {errorSentence} from "../lib/errors";
import {failedPaths, keptResults} from "./results";

/** What a runner tab shows. */
export enum Phase {
    Setup = 'setup',
    Running = 'running',
    Done = 'done',
}

/** The most requests a run may send, iterations included; Go's runner.MaxSends, which refuses more. */
export const MAX_SENDS = 5000;

/** A step not started yet: Go's zero value of State. */
export const QUEUED = State.$zero;

/** One request of the list, as it was when the list was read. */
export type RunRow = {
    path: string;
    name: string;
    method: Method;
    url: string;
    /** How many tests its script declares; a count of the calls written, not of those run. */
    tests: number;
    on: boolean;
};

/**
 * What came of a step. A run just made has the whole of Go's Outcome; one from
 * Test history only what is kept of it, so the rest may be missing.
 */
type StepOutcome = {
    response: Pick<Response, 'status' | 'line' | 'duration' | 'size'> & Partial<Response>;
    pre?: StepResult | null;
    tests?: StepResult | null;
};
export type StepResult = Pick<Result, 'tests'> & Partial<Result>;

/** One request of one iteration, as the run left it. */
export type RunStepView = {
    state: State;
    outcome?: StepOutcome;
    error?: string;
    /** What stopped a step of a run from Test history, in the one line kept of it. */
    failure?: string;
    /** The address with its variables filled, while it is sending. */
    url?: string;
};

export type Runner = {
    /** The tab's ID, which is also the run's in RunService. */
    id: number;
    collection: string;
    /** Empty for the whole collection. */
    folder: string;
    /** The list in run order; unchecked rows are left out of a run. */
    rows: RunRow[];
    environment: string;
    iterations: number;
    delay: number;
    stopOnFailure: boolean;
    keepVariables: boolean;
    keepResponses: boolean;
    phase: Phase;
    paused: boolean;
    /** The rows that went into the last run, in order. */
    ran: RunRow[];
    /** Every step of the last run: ran.length for each iteration. */
    steps: RunStepView[];
    summary?: Summary;
    /** Set while the results shown were opened from Test history, not run in this tab. */
    kept?: {
        /** The name of the environment it ran with, which may be gone; empty for none. */
        environment: string;
    };
    /** The number the last run is kept under; none if it could not be kept. */
    number?: number;
    /** Why the last run could not be kept. */
    problem?: string;
    /** Why the run could not start, or broke off. */
    error?: string;
    started?: number;
    ended?: number;
    /** The step whose details are shown, if one is chosen. */
    selected?: number;
};

const [runners, setRunners] = createStore({open: [] as Runner[]});
export {runners};

let lastId = 0;

// The run in flight of each tab, to stop it; and what each run's rows are saved
// as, for History. Not in the store, as nothing draws them.
const calls = new Map<number, CancellablePromise<Finished>>();
const sentAs = new Map<number, ReturnType<typeof forRun>[]>();

/** The runner tab shown, if one is. */
export const shownRunner = () => runners.open.find((r) => r.id === state.runner);

/** What a runner runs, for its tab and heading. */
export const runnerName = (runner: Runner) => runner.folder || runner.collection;

/** A runner tab's title: "Run #12 · Posts" once a run is kept. */
export const runnerTitle = (runner: Runner) => `Run${runner.number ? ` #${runner.number}` : ''} · ${runnerName(runner)}`;

const TEST_CALL = /\b(?:wa|pm)\.test\s*\(/g;
const countTests = (source: string) => source.match(TEST_CALL)?.length ?? 0;

function toRow(saved: Saved): RunRow {
    const tab = state.open.find((r) => r.path === saved.path);
    return {
        path: saved.path,
        name: saved.request.name,
        method: (tab?.method ?? saved.request.method) as Method,
        url: tab?.url ?? saved.request.url,
        tests: countTests(tab?.tests ?? saved.request.tests),
        on: true,
    };
}

/** A folder's saved requests; for the whole collection, those in no folder and then each folder's. */
function listed(collection: string, folder: string): Saved[] {
    const all = (library().requests ?? []).filter((r) => r.collection === collection);
    if (folder) return all.filter((r) => r.folder === folder);
    const folders = library().collections?.find((c) => c.name === collection)?.folders ?? [];
    return [...all.filter((r) => !r.folder), ...folders.flatMap((name) => all.filter((r) => r.folder === name))];
}

/**
 * The list read again from the files: the rows known from before first, in their
 * order and with their ticks, then the others, checked or not. A deleted request is left out.
 */
function listedAgain(collection: string, folder: string, before: RunRow[], checkOthers: boolean): RunRow[] {
    const fresh = listed(collection, folder).map(toRow);
    const known = new Map(before.map((row, i) => [row.path, {row, i}]));
    const kept = fresh.filter((row) => known.has(row.path)).sort((a, b) => known.get(a.path)!.i - known.get(b.path)!.i);
    const others = fresh.filter((row) => !known.has(row.path));
    return [
        ...kept.map((row) => ({...row, on: known.get(row.path)!.row.on})),
        ...others.map((row) => ({...row, on: checkOthers})),
    ];
}

function change(id: number, edit: (runner: Runner) => void) {
    setRunners((s) => {
        const runner = s.open.find((r) => r.id === id);
        if (runner) edit(runner);
    });
}

/** The runner tab of a folder, or of the whole collection if folder is empty; not one showing a run from Test history. */
export const runnerOf = (collection: string, folder: string) =>
    runners.open.find((r) => r.collection === collection && r.folder === folder && !r.kept);

/**
 * Show the runner of a folder, or of the whole collection if folder is empty,
 * opening a tab for it if there is none.
 */
export function openRunner(collection: string, folder = '') {
    const open = runnerOf(collection, folder);
    if (open) {
        showRunner(open.id);
        return;
    }
    const runner: Runner = {
        id: ++lastId,
        collection,
        folder,
        rows: listed(collection, folder).map(toRow),
        environment: settings().environment,
        iterations: 1,
        delay: 0,
        stopOnFailure: false,
        keepVariables: true,
        keepResponses: true,
        phase: Phase.Setup,
        paused: false,
        ran: [],
        steps: [],
    };
    setRunners((s) => { s.open.push(runner); });
    showRunner(runner.id);
}

/**
 * Show the results of a run from Test history. The tab that has them already is
 * shown again: if the run was made there, it has the responses too.
 */
export function openKeptRun(collection: string, run: Run) {
    // The time too, as the numbers start again from 1 once the history is cleared.
    const open = runners.open.find((r) => r.phase === Phase.Done && r.collection === collection
        && r.number === run.number && r.summary?.millis === run.summary.millis);
    if (open) {
        showRunner(open.id);
        return;
    }
    const {ran, steps} = keptResults(run);
    const runner: Runner = {
        id: ++lastId,
        collection,
        folder: run.folder,
        // to run it again: only what it ran is checked
        rows: listedAgain(collection, run.folder, ran, false),
        environment: environments().find((e) => e.name === run.environment)?.id ?? '',
        iterations: run.iterations,
        delay: run.delay,
        stopOnFailure: run.stopOnFailure,
        keepVariables: run.keepVariables,
        keepResponses: true,
        phase: Phase.Done,
        paused: false,
        ran,
        steps,
        summary: run.summary,
        kept: {environment: run.environment},
        number: run.number,
        started: run.at,
    };
    setRunners((s) => { s.open.push(runner); });
    showRunner(runner.id);
}

/** Go back to the list, read again from the files, keeping the order and the ticks that still apply. */
export function editRun(id: number) {
    change(id, (r) => {
        r.rows = listedAgain(r.collection, r.folder, r.rows, true);
        r.phase = Phase.Setup;
        r.kept = undefined;
    });
}

type Options = Pick<Runner, 'environment' | 'iterations' | 'delay' | 'stopOnFailure' | 'keepVariables' | 'keepResponses'>;

export function setRunOption<K extends keyof Options>(id: number, key: K, value: Options[K]) {
    change(id, (r) => { (r as Options)[key] = value; });
}

export function checkRow(id: number, index: number, on: boolean) {
    change(id, (r) => { r.rows[index].on = on; });
}

export function checkAll(id: number, on: boolean) {
    change(id, (r) => { for (const row of r.rows) row.on = on; });
}

/** Put the runner tabs in the order of these ids, as the tab strip shows them (tabStrip.ts). */
export function orderRunnerTabs(ids: number[]) {
    setRunners((s) => {
        const ordered = ids.map((id) => s.open.find((r) => r.id === id)).filter((r) => r !== undefined);
        if (ordered.length === s.open.length) s.open.splice(0, s.open.length, ...ordered);
    });
}

/** Move a row to another place in the list. */
export function moveRow(id: number, from: number, to: number) {
    change(id, (r) => {
        if (from === to || to < 0 || to >= r.rows.length) return;
        const [row] = r.rows.splice(from, 1);
        r.rows.splice(to, 0, row);
    });
}

export function selectStep(id: number, step: number | undefined) {
    change(id, (r) => { r.selected = step; });
}

/** The rows wanted, in order, and what each would send; a request deleted since the list was read is left out. */
function toSend(rows: RunRow[], wanted: (row: RunRow) => boolean) {
    const saved = new Map((library().requests ?? []).map((r) => [r.path, r]));
    const ran = rows.filter((row) => wanted(row) && saved.has(row.path));
    const sending = ran.map((row) => forRun(saved.get(row.path)!));
    const items: RunItem[] = ran.map((row, i) => ({path: row.path, request: {...sending[i].outgoing, name: row.name}, inherits: sending[i].inherits}));
    return {ran, sending, items};
}

/** What the checked rows would do with variables, and the checks shown before the run. */
export type RunCheck = {
    /** By path: the variables a request sets and reads. */
    uses: Map<string, Uses>;
    findings: Finding[];
};

/** Read the checked rows, in order, for variables used before anything sets them, and tokens, passwords and keys missing. */
export async function checkRun(runner: Runner): Promise<RunCheck> {
    const {ran, items} = toSend(runner.rows, (row) => row.on);
    const review = await RunService.Check(runner.collection, runner.environment, items);
    return {
        uses: new Map(ran.map((row, i) => [row.path, review.uses?.[i] ?? {sets: [], reads: []}])),
        findings: review.findings ?? [],
    };
}

/**
 * Send the checked rows, in order; or, given only, those of its paths, in the
 * list's order, whether checked or not.
 */
export async function startRun(id: number, only?: string[]) {
    const runner = runners.open.find((r) => r.id === id);
    if (!runner || runner.phase === Phase.Running) return;
    const {ran, sending, items} = toSend(runner.rows, (row) => (only ? only.includes(row.path) : row.on));
    // checked before the rows of the run are made and drawn; the setup page says why it does not start
    if (!ran.length || ran.length * runner.iterations > MAX_SENDS) return;
    sentAs.set(id, sending);

    change(id, (r) => {
        r.ran = ran.map((row) => ({...row}));
        r.steps = Array.from({length: ran.length * r.iterations}, () => ({state: QUEUED}));
        r.phase = Phase.Running;
        r.paused = false;
        r.summary = undefined;
        r.kept = undefined;
        r.number = undefined;
        r.problem = undefined;
        r.error = undefined;
        r.selected = undefined;
        r.started = Date.now();
        r.ended = undefined;
    });
    const plan = {
        items,
        iterations: runner.iterations,
        delay: runner.delay,
        stopOnFailure: runner.stopOnFailure,
    };
    const options = {
        collection: runner.collection,
        environment: runner.environment,
        keepVariables: runner.keepVariables,
        keepResponses: runner.keepResponses,
        send: sendOptions(),
    };
    const call = RunService.Start(id, runner.folder, plan, options);
    calls.set(id, call);
    try {
        const finished = await call;
        change(id, (r) => {
            r.summary = finished.summary;
            r.number = finished.number || undefined;
            r.problem = finished.problem || undefined;
        });
    } catch (error) {
        if (!(error instanceof CancelError)) {
            change(id, (r) => { r.error = errorSentence(error); });
        }
    } finally {
        calls.delete(id);
        change(id, (r) => {
            r.phase = Phase.Done;
            r.paused = false;
            r.ended = Date.now();
            // what a stop left unsent
            for (const step of r.steps) {
                if (step.state === QUEUED || step.state === State.Sending) step.state = State.NotRun;
            }
        });
        // a script may have changed the environment's file
        if (options.keepVariables) await refreshEnvironments();
    }
}

const isSaved = (path: string) => !!library().requests?.some((r) => r.path === path);

/** The requests that failed in the last run and are still saved: those that can be sent again. */
export const failedToRerun = (runner: Runner) => failedPaths(runner).filter(isSaved);

/**
 * Whether the last run can be made again as it was. Not when all its requests
 * are gone, nor when its environment is: it must not go out with none instead.
 */
export const canRunAgain = (runner: Runner) =>
    runner.rows.some((row) => row.on && isSaved(row.path))
    && !(runner.kept?.environment && !runner.environment);

/** Send what failed in the last run again, or all of it if nothing did. A run that cannot be made again goes to its list instead. */
export function runAgain(id: number) {
    const runner = runners.open.find((r) => r.id === id);
    if (!runner) return;
    if (!canRunAgain(runner)) {
        editRun(id);
        return;
    }
    const failing = failedToRerun(runner);
    void startRun(id, failing.length ? failing : undefined);
}

/** The headers and body a request of the last run sends, as written, their variables unfilled. */
export const sentRequest = (id: number, index: number) => sentAs.get(id)?.[index]?.written;
export const sentBody = (id: number, index: number) => sentRequest(id, index)?.body ?? '';

/** Stop a run: the request in flight is cancelled, and the rest are not sent. It still ends on its results. */
export function stopRun(id: number) {
    if (calls.has(id)) RunService.Stop(id).catch(failed('Could not stop the run'));
}

/** Hold a run after the request in flight. It shows as paused once Go has it. */
export function pauseRun(id: number) {
    RunService.Pause(id)
        .then(() => change(id, (r) => { r.paused = true; }))
        .catch(failed('Could not pause the run'));
}

export function resumeRun(id: number) {
    RunService.Resume(id)
        .then(() => change(id, (r) => { r.paused = false; }))
        .catch(failed('Could not resume the run'));
}

/** Close a runner tab, stopping its run. The request tabs are shown again. */
export function closeRunner(id: number) {
    calls.get(id)?.cancel();
    sentAs.delete(id);
    const index = runners.open.findIndex((r) => r.id === id);
    // splice(-1) would close the last runner tab instead
    if (index < 0) return;
    const shown = state.runner === id;
    setRunners((s) => { s.open.splice(index, 1); });
    if (shown) showRunner(undefined);
}

/** A step that has ended goes into History, as a lone send does. */
function recordStep(id: number, collection: string, index: number, outcome: Outcome) {
    const sent = sentAs.get(id)?.[index];
    if (!sent) return;
    // a variable with no value, or a script that failed, stops a request before it goes
    if (stoppedBeforeSending(outcome.response.failure) || outcome.pre?.error) return;
    record(collection, {at: Date.now(), request: sent.file, status: outcome.response.status, duration: outcome.response.duration});
}

Events.On(RunStep, (event) => {
    const {run, step, url} = event.data;
    const runner = runners.open.find((r) => r.id === run);
    if (!runner) return;
    const at = step.iteration * runner.ran.length + step.index;
    change(run, (r) => {
        if (!r.steps[at]) return;
        // the address it went to stays, for its details
        r.steps[at] = {state: step.state, outcome: step.outcome ?? undefined, error: step.error || undefined, url: url || r.steps[at].url};
    });
    if (step.outcome) recordStep(run, runner.collection, step.index, step.outcome);
});

// Another collection shown: its runners close, as its request tabs do.
createRoot(() => createEffect(
    () => currentCollection(),
    (collection) => {
        for (const runner of runners.open.filter((r) => r.collection !== collection)) closeRunner(runner.id);
    },
));
