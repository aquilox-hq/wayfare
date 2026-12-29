// Reading a run's results: what failed, why, and where a variable came from. Pure
// functions of a runner; the runner tabs themselves are in runner.ts.
import {State} from "../../bindings/wayfare/internal/core/runner";
import type {Run} from "../../bindings/wayfare/internal/store/runs";
import {countTests, testsStatus} from "../lib/tests";
import type {Method} from "../lib/method";
import type {Runner, RunRow, RunStepView} from "./runner";

/**
 * A run from Test history, as the results page reads one: its requests, and its
 * steps with what is kept of each. No address, header or body is.
 */
export function keptResults(run: Run): {ran: RunRow[]; steps: RunStepView[]} {
    const kept = run.steps ?? [];
    return {
        // the first iteration has each request once
        ran: kept.slice(0, kept.length / run.iterations).map((step) => ({
            path: step.path, name: step.name, method: step.method as Method, url: '', tests: 0, on: true,
        })),
        steps: kept.map((step) => ({
            state: step.state,
            failure: step.failure || undefined,
            // the tests of both scripts are kept as one list
            outcome: {
                response: {status: step.status, line: step.line, duration: step.duration, size: step.size},
                tests: step.tests?.length ? {tests: step.tests} : undefined,
            },
        })),
    };
}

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
export const testCount = (step: RunStepView) => countTests([...(step.outcome?.pre?.tests ?? []), ...(step.outcome?.tests?.tests ?? [])]);

/** How a step's tests went, tinted as the response's Tests tab is (`testsStatus`). */
export const stepTestsStatus = (step: RunStepView) =>
    testsStatus(testCount(step), !!(step.outcome?.pre?.error || step.outcome?.tests?.error
        // of a kept step that was answered, only a script can have failed
        || (step.failure && step.outcome?.response.status)));

/** Why a failed step failed, in one line: its first failing test, or what stopped it. */
export function whyFailed(step: RunStepView) {
    if (step.failure) return {title: step.failure, detail: ''};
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
