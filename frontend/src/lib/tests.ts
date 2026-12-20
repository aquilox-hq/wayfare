// How the tests of a send went: counted, and as a colour with words for it. The
// response's Tests tab and the console show a send's tests alike from these.
import type {Test} from "../../bindings/wayfare/internal/core/script";
import type {ResultVariant} from "../design-system";

/** How many tests ran, skipped ones aside, and how many of those passed. */
export type TestCount = {passed: number; total: number};

/** The tests that ran and passed. Go sends an empty list as null. */
export function countTests(tests: Test[] | null): TestCount {
    const ran = (tests ?? []).filter((t) => !t.skipped);
    return {passed: ran.filter((t) => t.passed).length, total: ran.length};
}

/** A count as a chip reads it, such as "3/4". */
export const countText = (count: TestCount) => `${count.passed}/${count.total}`;

/** All passed is green, some failed amber, all failed red. */
export const testsVariant = (passed: number, failed: number): ResultVariant => (failed ? (passed ? 'warning' : 'danger') : 'success');

const VARIANT_LABELS: Record<ResultVariant, string> = {
    success: 'All tests passed',
    warning: 'Some tests failed',
    danger: 'Tests failed',
};

/**
 * The tint of a count, and what it stands for: red if a script could not run to
 * its end (`broke`), as its tests may not all have run; else by how they went.
 * None when no test ran and nothing broke.
 */
export function testsStatus(count: TestCount, broke: boolean): {variant: ResultVariant; label: string} | undefined {
    if (broke) return {variant: 'danger', label: VARIANT_LABELS.danger};
    if (!count.total) return undefined;
    const variant = testsVariant(count.passed, count.total - count.passed);
    return {variant, label: VARIANT_LABELS[variant]};
}
