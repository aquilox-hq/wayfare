import {describe, expect, it} from 'vitest';
import {State} from '../../bindings/wayfare/internal/core/runner';
import type {Run} from '../../bindings/wayfare/internal/store/runs';
import {failedPaths, groupState, keptResults, setBefore, stepTestsStatus, testCount, whyFailed} from './results';
import type {Runner, RunStepView} from './runner';

// Only the fields these functions read; the rest of a runner is the screen's.
const step = (parts: object) => parts as unknown as RunStepView;
const runnerOf = (paths: string[], steps: RunStepView[]) => ({ran: paths.map((path) => ({path})), steps}) as unknown as Runner;

const test = (name: string, passed: boolean, skipped = false) => ({name, passed, skipped, error: passed ? '' : `${name} was wrong`});

describe('failedPaths', () => {
    it('names each failed request once, over every iteration', () => {
        const failed = step({state: State.Failed});
        const passed = step({state: State.Passed});
        // two requests, run three times
        const runner = runnerOf(['a', 'b'], [passed, failed, failed, failed, passed, passed]);
        expect(failedPaths(runner)).toEqual(['b', 'a']);
    });
});

describe('setBefore', () => {
    it('gives the latest earlier step that changed each variable', () => {
        const sets = (...names: string[]) => step({outcome: {tests: {changes: names.map((name) => ({name}))}}});
        const runner = runnerOf(['a'], [sets('token', 'id'), sets('token'), sets('late')]);
        expect([...setBefore(runner, 2)]).toEqual([['token', 1], ['id', 0]]);
    });
});

describe('testCount', () => {
    it('counts the tests of both scripts, skipped ones aside', () => {
        const counted = testCount(step({outcome: {
            pre: {tests: [test('one', true)]},
            tests: {tests: [test('two', false), test('three', true, true)]},
        }}));
        expect(counted).toEqual({passed: 1, total: 2});
    });
});

describe('whyFailed', () => {
    it('says why a request could not be tried or sent', () => {
        expect(whyFailed(step({error: 'no such file'}))).toEqual({title: 'Could not be tried', detail: 'no such file'});
        const failure = {title: 'Could not connect', message: 'refused'};
        expect(whyFailed(step({outcome: {response: {failure}}}))).toEqual({title: 'Could not connect', detail: 'refused'});
    });

    it('gives the first failing test, or else the script error', () => {
        const tested = step({outcome: {response: {}, tests: {tests: [test('one', true), test('two', false)]}}});
        expect(whyFailed(tested)).toEqual({title: 'two', detail: 'two was wrong'});
        const broken = step({outcome: {response: {}, tests: {tests: [], error: 'x is not defined'}}});
        expect(whyFailed(broken)).toEqual({title: 'The script failed', detail: 'x is not defined'});
    });
});

describe('stepTestsStatus', () => {
    it('tints a step as the Tests tab does: green, amber when some failed, red when none passed or a script broke', () => {
        const ran = (tests: ReturnType<typeof test>[], error = '') => step({outcome: {tests: {tests, error}}});
        expect(stepTestsStatus(ran([test('a', true), test('b', true)]))?.variant).toBe('success');
        expect(stepTestsStatus(ran([test('a', true), test('b', false)]))?.variant).toBe('warning');
        expect(stepTestsStatus(ran([test('a', false)]))?.variant).toBe('danger');
        expect(stepTestsStatus(ran([test('a', true)], 'x is not defined'))?.variant).toBe('danger');
        expect(stepTestsStatus(ran([]))).toBeUndefined();
    });
});

describe('groupState', () => {
    const of = (...states: State[]) => groupState(states.map((state) => step({state})));

    it('shows a failure over everything else, then what is still to come', () => {
        expect(of(State.Passed, State.Failed, State.Sending)).toBe(State.Failed);
        expect(of(State.Passed, State.Sending, State.$zero)).toBe(State.Sending);
        expect(of(State.Passed, State.$zero)).toBe(State.$zero);
        expect(of(State.Passed, State.NotRun)).toBe(State.NotRun);
        expect(of(State.Passed, State.Passed)).toBe(State.Passed);
    });
});

describe('keptResults', () => {
    const kept = (parts: object) => ({name: 'Login', method: 'POST', path: 'a', state: State.Passed, status: 200, line: '200 OK', duration: 12, size: 5, failure: '', tests: [], ...parts});
    const runOf = (iterations: number, steps: object[] | null) => ({iterations, steps}) as unknown as Run;

    it('names each request once, and gives the steps of every iteration', () => {
        const {ran, steps} = keptResults(runOf(2, [kept({}), kept({path: 'b', name: 'List'}), kept({}), kept({path: 'b', name: 'List'})]));
        expect(ran.map((row) => [row.path, row.name])).toEqual([['a', 'Login'], ['b', 'List']]);
        expect(steps).toHaveLength(4);
        expect(steps[0].outcome?.response).toEqual({status: 200, line: '200 OK', duration: 12, size: 5});
    });

    it('counts the tests, and says which one failed', () => {
        const {steps: [tested]} = keptResults(runOf(1, [kept({state: State.Failed, tests: [test('one', true), test('two', false)]})]));
        expect(testCount(tested)).toEqual({passed: 1, total: 2});
        expect(whyFailed(tested)).toEqual({title: 'two', detail: 'two was wrong'});
    });

    it('says what stopped a step, and marks its tests only when a script broke', () => {
        const {steps: [unsent, broken]} = keptResults(runOf(1, [
            kept({state: State.Failed, status: 0, line: '', failure: 'Could not connect'}),
            kept({state: State.Failed, failure: 'The script failed: x is not defined'}),
        ]));
        expect(whyFailed(unsent)).toEqual({title: 'Could not connect', detail: ''});
        expect(stepTestsStatus(unsent)).toBeUndefined();
        expect(stepTestsStatus(broken)?.variant).toBe('danger');
    });

    it('reads a run with no steps', () => {
        expect(keptResults(runOf(1, null))).toEqual({ran: [], steps: []});
    });
});
