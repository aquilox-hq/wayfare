import {createSignal, For, Show} from "solid-js";
import {Scope, type Change, type Log, type Result, type Test} from "../../bindings/wayfare/internal/core/script";
import {Disclosure, Divided, StatusBadge, StatusIcon, Text} from "../design-system";
import {LEVEL_TONES} from "../lib/console";
import {countTests, countText, testsStatus, testsVariant} from "../lib/tests";
import {Menu} from "../shell/menus";
import {active} from "../request/store";
import type {StepResult} from "../runner/runner";

/** Go sends an empty list as null. */
const testsOf = (result?: StepResult | null) => result?.tests ?? [];

/** The tests that were run, from both scripts. */
const ran = () => countTests([...testsOf(active().preResult), ...testsOf(active().testResult)]);

/** What the tab of a response says it found, such as "3/4"; empty when no tests ran. */
export const testsTabCount = () => (ran().total ? countText(ran()) : '');

/** The tint of the count (`testsStatus`). */
export const testsTabStatus = () => testsStatus(ran(), !!(active().preResult?.error || active().testResult?.error));

const PASSED = 'Passed';
const FAILED = 'Failed';
const SKIPPED = 'Skipped';

const places: Partial<Record<Scope, string>> = {
    [Scope.ScopeEnvironment]: 'the environment',
    [Scope.ScopeCollection]: "the collection's variables",
    [Scope.ScopeGlobals]: 'the global variables',
};

const changeText = (c: Change) => (c.removed ? `Removed ${c.name} from ${places[c.scope] ?? c.scope}` : `Set ${c.name} in ${places[c.scope] ?? c.scope}`);

/**
 * One test: a check or a cross, its name, and for a failure the reason. `dense`
 * fits it to a log read line by line, such as the console's.
 */
export function TestRow(props: {test: Test; dense?: boolean}) {
    return (
        <li class={['flex items-start', props.dense ? 'gap-2' : 'gap-3 py-2']}>
            <span class={['flex items-center', props.dense ? 'h-4' : 'h-5']}>
                <Show when={!props.test.skipped} fallback={<Text tone="faint" class="w-3.5 text-center" aria-hidden="true">–</Text>}>
                    <StatusIcon variant={props.test.passed ? 'success' : 'danger'} label={props.test.passed ? PASSED : FAILED}/>
                </Show>
            </span>
            <div class="flex min-w-0 flex-col">
                <Text variant={props.dense ? 'code-dense' : 'body'} tone={props.test.skipped ? 'faint' : undefined} select class="break-words" data-menu={Menu.Text}>
                    {props.test.name}
                    <Show when={props.test.skipped}><span class="sr-only"> ({SKIPPED})</span></Show>
                </Text>
                <Show when={props.test.error}>
                    <Text variant={props.dense ? 'code-dense' : 'code'} tone="danger" select class="break-words whitespace-pre-wrap" data-menu={Menu.Text}>{props.test.error}</Text>
                </Show>
            </div>
        </li>
    );
}

/** What one script found, as a section that folds: its tests, error, console and the variables it changed. A run from Test history has the tests alone. */
export function Findings(props: {result: StepResult; title: string; expectsTests?: boolean}) {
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
                <Disclosure open={open()} controls={body} onToggle={() => setOpen(!open())} class="flex-1">
                    <Text variant="strong">{props.title}</Text>
                </Disclosure>
                <Show when={run().length}>
                    <span role="status"><StatusBadge variant={variant()} label={summary()}/></span>
                </Show>
                <Show when={props.result.millis !== undefined}>
                    <Text variant="code-sm" tone="faint">{props.result.millis} ms</Text>
                </Show>
            </div>
            <div id={body} class="mt-2 flex flex-col gap-3 pl-6" hidden={!open()}>
                <Show when={props.result.error}>
                    <div class="flex flex-col gap-1">
                        <StatusBadge variant="danger" label="Script error"/>
                        <Text as="p" variant="code" tone="muted" select class="break-words whitespace-pre-wrap" data-menu={Menu.Text}>{props.result.error}</Text>
                    </div>
                </Show>
                <Show when={props.expectsTests && !tests().length && !props.result.error}>
                    <Text as="p" tone="faint">The script ran, but called no tests.</Text>
                </Show>
                <Show when={tests().length}>
                    <ul class="flex flex-col">
                        <For each={tests()}>{(test) => <TestRow test={test}/>}</For>
                    </ul>
                </Show>
                <Show when={changes().length}>
                    <div class="flex flex-col gap-1">
                        <Text as="h4" variant="label" tone="muted">Variables the script changed</Text>
                        <Text as="ul" tone="muted" select class="flex list-disc flex-col gap-0.5 pl-5" data-menu={Menu.Text}>
                            <For each={changes()}>{(change) => <li>{changeText(change)}</li>}</For>
                        </Text>
                    </div>
                </Show>
                <Show when={logs().length}>
                    <div class="flex flex-col gap-1">
                        <Text as="h4" variant="label" tone="muted">Console</Text>
                        <Text as="pre" variant="code" tone="muted" class="break-words whitespace-pre-wrap" data-menu={Menu.Text}>
                            <For each={logs()}>{(log) => <LogLine log={log}/>}</For>
                        </Text>
                    </div>
                </Show>
            </div>
        </section>
    );
}

/** One console line, on a line of its own. A warning or error starts with its level, named as well as coloured; other lines need no label. */
function LogLine(props: {log: Log}) {
    const tone = () => LEVEL_TONES[props.log.level];
    return (
        <span class="block">
            <Show when={tone()}>{(t) => <Text tone={t()}>{props.log.level} </Text>}</Show>
            {props.log.text}
        </span>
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
                <Text as="p" tone="faint" class="m-auto">
                    {active().sending || !(active().response || active().failure) ? 'Send the request to run its scripts.'
                        : active().tests.trim() || active().pre.trim() ? 'The scripts found nothing to show.'
                            : 'This request has no scripts. Write some on the Scripts tab.'}
                </Text>
            }
        >
            <Divided class="-m-3 flex flex-col">
                <Show when={before()}>{(result) => <Findings result={result()} title="Before request"/>}</Show>
                <Show when={after()}>
                    {(result) => <Findings result={result()} title="After response" expectsTests/>}
                </Show>
            </Divided>
        </Show>
    );
}
