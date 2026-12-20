// Reading a run's results: what failed, why, and where a variable came from. Pure
// functions of a runner; the runner tabs themselves are in runner.ts.
import {State} from "../../bindings/wayfare/internal/core/runner";
import type {ResultVariant} from "../design-system";
import type {Runner, RunStepView} from "./runner";

/** The paths of the requests that failed in the last run, once each, in run order. */
export const failedPaths = (runner: Runner) =>
    [...new Set(runner.steps.flatMap((step, n) => (step.state === State.Failed ? [runner.ran[n % runner.ran.length].path] : [])))];

/**
 * The variables that steps before one set or removed, each with the latest step
 * that did, so that a request can say where a value came from.
 */
export function setBefore(runner: Runner, before: number) {
    const by = new Map<string, number>();
    runner.steps.slice(0, before).forEach((step, n) => {
        for (const result of [step.outcome?.pre, step.outcome?.tests]) {
            for (const change of result?.changes ?? []) by.set(change.name, n);
        }
    });
    return by;
}

/** The tests of a step that passed, and all those that ran (skipped ones aside). */
export function testCount(step: RunStepView) {
    const all = [...(step.outcome?.pre?.tests ?? []), ...(step.outcome?.tests?.tests ?? [])].filter((t) => !t.skipped);
    return {passed: all.filter((t) => t.passed).length, total: all.length};
}

/** How a step's tests went, as a colour: green if all passed, red if not. */
export const countVariant = (count: {passed: number; total: number}): ResultVariant =>
    count.passed === count.total ? 'success' : 'danger';

/** Why a failed step failed, in one line: its first failing test, or what stopped it. */
export function whyFailed(step: RunStepView) {
    if (step.error) return {title: 'Could not be tried', detail: step.error};
    const failure = step.outcome?.response.failure;
    if (failure) return {title: failure.title, detail: failure.message};
    for (const result of [step.outcome?.pre, step.outcome?.tests]) {
        const test = result?.tests?.find((t) => !t.passed && !t.skipped);
        if (test) return {title: test.name, detail: test.error};
        if (result?.error) return {title: 'The script failed', detail: result.error};
    }
    return {title: 'Failed', detail: ''};
}

/**
 * The state of a segment that stands for several steps: the one most worth
 * seeing, so that a single failure among them still shows.
 */
export function groupState(steps: RunStepView[]) {
    const has = (state: State) => steps.some((s) => s.state === state);
    return [State.Failed, State.Sending, State.$zero, State.NotRun].find(has) ?? State.Passed;
}
