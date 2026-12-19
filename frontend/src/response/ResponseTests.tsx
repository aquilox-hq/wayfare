import {createSignal, For, Show} from "solid-js";
import {Scope, type Change, type Result, type Test} from "../../bindings/wayfare/internal/core/script";
import {Icon, IconName, type ResultVariant, StatusBadge, StatusIcon} from "../design-system";
import {Menu} from "../shell/menus";
import {active} from "../request/store";

/** Go sends an empty list as null. */
const testsOf = (result?: Result | null) => result?.tests ?? [];

/** The tests that were run, from both scripts. */
const ran = () => [...testsOf(active().preResult), ...testsOf(active().testResult)].filter((t) => !t.skipped);

/** What the tab of a response says it found, such as "3/4"; empty when no tests ran. */
export function testCount(): string {
    const tests = ran();
    return tests.length ? `${tests.filter((t) => t.passed).length}/${tests.length}` : '';
}

/** All passed is green, some failed amber, all failed red. */
const testsVariant = (passed: number, failed: number): ResultVariant => (failed ? (passed ? 'warning' : 'danger') : 'success');

const VARIANT_LABELS: Record<ResultVariant, string> = {
    success: 'All tests passed',
    warning: 'Some tests failed',
    danger: 'Tests failed',
};

/** The tint of the count: red if any test failed or a script could not run, green if all passed. */
export function testStatus(): {variant: ResultVariant; label: string} | undefined {
    const tests = ran();
    if (active().preResult?.error || active().testResult?.error) return {variant: 'danger', label: VARIANT_LABELS.danger};
    if (!tests.length) return undefined;
    const passed = tests.filter((t) => t.passed).length;
    const variant = testsVariant(passed, tests.length - passed);
    return {variant, label: VARIANT_LABELS[variant]};
}

const PASSED = 'Passed';
const FAILED = 'Failed';
const SKIPPED = 'Skipped';

const empty = 'm-auto text-faint';

const places: Partial<Record<Scope, string>> = {
    [Scope.ScopeEnvironment]: 'the environment',
    [Scope.ScopeCollection]: "the collection's variables",
    [Scope.ScopeGlobals]: 'the global variables',
};

const changeText = (c: Change) => (c.removed ? `Removed ${c.name} from ${places[c.scope] ?? c.scope}` : `Set ${c.name} in ${places[c.scope] ?? c.scope}`);

/** One test: a check or a cross, its name, and for a failure the reason. */
function TestRow(props: {test: Test}) {
    return (
        <li class="flex items-start gap-3 py-1.5">
            <span class="flex h-5 items-center">
                <Show when={!props.test.skipped} fallback={<span class="w-3.5 text-center text-faint" aria-hidden="true">–</span>}>
                    <StatusIcon variant={props.test.passed ? 'success' : 'danger'} label={props.test.passed ? PASSED : FAILED}/>
                </Show>
            </span>
            <div class="flex min-w-0 flex-col">
                <span class={['type-body select-text break-words', {'text-faint': props.test.skipped}]} data-menu={Menu.Text}>
                    {props.test.name}
                    <Show when={props.test.skipped}><span class="sr-only"> ({SKIPPED})</span></Show>
                </span>
                <Show when={props.test.error}>
                    <span class="type-code text-danger break-words whitespace-pre-wrap select-text" data-menu={Menu.Text}>{props.test.error}</span>
                </Show>
            </div>
        </li>
    );
}

/** What one script found, as a section that folds: its tests, error, console and the variables it changed. */
export function Findings(props: {result: Result; title: string; expectsTests?: boolean}) {
    const [open, setOpen] = createSignal(true);
    const tests = () => testsOf(props.result);
    const logs = () => props.result.logs ?? [];
    const changes = () => props.result.changes ?? [];
    const run = () => tests().filter((t) => !t.skipped);
    const passed = () => run().filter((t) => t.passed).length;
    const failed = () => run().length - passed();
    const skipped = () => tests().length - run().length;
    const summary = () => [
        passed() ? `${passed()} passed` : '',
        failed() ? `${failed()} failed` : '',
        skipped() ? `${skipped()} skipped` : '',
    ].filter(Boolean).join(', ');
    const variant = () => testsVariant(passed(), failed());
    const body = `${props.title.toLowerCase().replace(/\s+/g, '-')}-findings`;

    return (
        <section class="flex flex-col px-4 py-3">
            <div class="flex items-center gap-2">
                <button
                    type="button"
                    class="focus-ring -ml-1 flex min-w-0 flex-1 items-center gap-2 rounded-sm px-1 text-left type-body-strong"
                    aria-expanded={open() ? 'true' : 'false'}
                    aria-controls={body}
                    onClick={() => setOpen(!open())}
                >
                    <Icon name={IconName.CaretDown} size="xs" class={['text-faint', {'-rotate-90': !open()}]}/>
                    {props.title}
                </button>
                <Show when={run().length}>
                    <span role="status"><StatusBadge variant={variant()} label={summary()}/></span>
                </Show>
                <span class="type-code-sm text-faint">{props.result.millis} ms</span>
            </div>
            <div id={body} class="mt-2 flex flex-col gap-3 pl-6" hidden={!open()}>
                <Show when={props.result.error}>
                    <div class="flex flex-col gap-1">
                        <StatusBadge variant="danger" label="Script error"/>
                        <p class="type-code text-muted break-words whitespace-pre-wrap select-text" data-menu={Menu.Text}>{props.result.error}</p>
                    </div>
                </Show>
                <Show when={props.expectsTests && !tests().length && !props.result.error}>
                    <p class="text-faint">The script ran, but called no tests.</p>
                </Show>
                <Show when={tests().length}>
                    <ul class="flex flex-col">
                        <For each={tests()}>{(test) => <TestRow test={test}/>}</For>
                    </ul>
                </Show>
                <Show when={changes().length}>
                    <div class="flex flex-col gap-1">
                        <h4 class="type-label text-muted">Variables the script changed</h4>
                        <ul class="flex list-disc flex-col gap-0.5 pl-5 text-muted select-text" data-menu={Menu.Text}>
                            <For each={changes()}>{(change) => <li>{changeText(change)}</li>}</For>
                        </ul>
                    </div>
                </Show>
                <Show when={logs().length}>
                    <div class="flex flex-col gap-1">
                        <h4 class="type-label text-muted">Console</h4>
                        <pre class="type-code text-muted break-words whitespace-pre-wrap" data-menu={Menu.Text}>{logs().join('\n')}</pre>
                    </div>
                </Show>
            </div>
        </section>
    );
}

/** Whether a script that ran has anything to show. */
const worthShowing = (result?: Result | null) =>
    !!result && !!(result.error || testsOf(result).length || (result.logs ?? []).length || (result.changes ?? []).length);

/** What the request's scripts found on the last send. */
export function ResponseTests() {
    const before = () => (worthShowing(active().preResult) ? active().preResult : undefined);
    const after = () => active().testResult ?? undefined;

    return (
        <Show
            when={before() || after()}
            fallback={
                <p class={empty}>
                    {active().sending || !(active().response || active().failure) ? 'Send the request to run its scripts.'
                        : active().tests.trim() || active().pre.trim() ? 'The scripts found nothing to show.'
                            : 'This request has no scripts. Write some on the Scripts tab.'}
                </p>
            }
        >
            <div class="-m-3 flex flex-col divide-y divide-border">
                <Show when={before()}>{(result) => <Findings result={result()} title="Before request"/>}</Show>
                <Show when={after()}>
                    {(result) => <Findings result={result()} title="After response" expectsTests/>}
                </Show>
            </div>
        </Show>
    );
}
