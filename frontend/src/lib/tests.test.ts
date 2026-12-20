import {describe, expect, it} from 'vitest';
import type {Test} from '../../bindings/wayfare/internal/core/script';
import {countTests, countText, testsStatus} from './tests';

const test = (passed: boolean, skipped = false): Test => ({name: 't', passed, skipped, error: ''});

describe('countTests', () => {
    it('counts the tests that ran, and those that passed', () => {
        const count = countTests([test(true), test(false), test(false, true)]);
        expect(count).toEqual({passed: 1, total: 2});
        expect(countText(count)).toBe('1/2');
    });

    it('takes null as no tests', () => {
        expect(countTests(null)).toEqual({passed: 0, total: 0});
    });
});

describe('testsStatus', () => {
    it('is green when all passed, amber when some failed, red when all failed', () => {
        expect(testsStatus({passed: 2, total: 2}, false)?.variant).toBe('success');
        expect(testsStatus({passed: 1, total: 2}, false)?.variant).toBe('warning');
        expect(testsStatus({passed: 0, total: 2}, false)?.variant).toBe('danger');
    });

    it('is red when a script broke, and nothing when no test ran', () => {
        expect(testsStatus({passed: 2, total: 2}, true)).toEqual({variant: 'danger', label: 'Tests failed'});
        expect(testsStatus({passed: 0, total: 0}, false)).toBeUndefined();
    });
});
