import {createMemo, createSignal, For, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {Bar, Button, Card, CodeEditor, Divided, Icon, IconName, MethodTag, panelId, ReadOnlyTable, StatusBadge, Tabs, Text} from "../design-system";
import {library} from "../collections/collections";
import {formatSize, formatTime, statusVariant} from "../lib/format";
import {layOut} from "../lib/pretty";
import {countText} from "../lib/tests";
import {Menu} from "../shell/menus";
import {stepTestsStatus, testCount, whyFailed} from "./results";
import {type Runner, sentRequest} from "./runner";
import {copySavedCurl} from "../request/curl";
import {openSaved, send} from "../request/store";
import {mediaType} from "../response/bodyView";
import {Findings} from "../response/ResponseTests";
import {SentBody} from "./SentBody";

enum Section {
    Tests = 'tests',
    Body = 'body',
    Headers = 'headers',
    Request = 'request',
}

const TABS = 'run-detail';
const NOT_KEPT = 'Responses are not kept in Test history.';
// a fresh editor document for each step shown
let docKeys = 0;

/** One step of a run, looked at closely: its tests, its response, and what was sent. */
export function RunDetail(props: {runner: Runner; at: number; onClose?: () => void}) {
    const [section, setSection] = createSignal(Section.Tests);
    const step = () => props.runner.steps[props.at];
    const index = () => props.at % props.runner.ran.length;
    const row = () => props.runner.ran[index()];
    const response = () => step().outcome?.response;
    const saved = () => library().requests?.find((r) => r.path === row().path);
    const sent = () => sentRequest(props.runner.id, index());
    const tests = () => testCount(step());
    const failed = () => step().state === State.Failed;
    // why a step has no tests to show
    const noTests = () => {
        if (props.runner.kept) return step().state === State.NotRun ? 'This request was not run.' : 'No tests ran.';
        return step().error ?? (response()?.failure ? whyFailed(step()).detail : 'This request has no scripts.');
    };
    // why a step that was answered has no body or headers to show, if they were not kept
    const missing = () => {
        if (!response()?.status) return undefined;
        if (props.runner.kept) return NOT_KEPT;
        return props.runner.keepResponses ? undefined : 'Responses were not kept for this run.';
    };
    const body = createMemo(() => {
        const r = response();
        if (!r?.body) return undefined;
        return {...layOut(r.body, mediaType(r)), key: ++docKeys};
    });
    const tabs = () => [
        {id: Section.Tests, label: 'Tests', count: tests().total ? countText(tests()) : undefined, status: stepTestsStatus(step())},
        {id: Section.Body, label: 'Body'},
        {id: Section.Headers, label: 'Headers'},
        {id: Section.Request, label: 'Request'},
    ];
    const resend = () => {
        const found = saved();
        if (!found) return;
        openSaved(found);
        void send();
    };

    return (
        <Card as="section" class="flex min-h-70 flex-1 flex-col overflow-hidden" aria-labelledby="run-detail-name">
            <Bar edge="bottom" class="flex flex-col gap-2 px-4 py-3">
                <div class="flex min-w-0 items-center gap-2">
                    <MethodTag method={row().method}/>
                    <Text as="h2" id="run-detail-name" variant="subtitle" class="min-w-0 flex-1 truncate">{row().name}</Text>
                    <Text variant="small" tone="faint" class="flex-none">Request {props.at + 1}</Text>
                    <Show when={props.onClose}>
                        <Button variant="ghost" size="tool" aria-label="Close details" onClick={() => props.onClose?.()}>
                            <Icon name={IconName.Close} size="sm"/>
                        </Button>
                    </Show>
                </div>
                <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                    <Show
                        when={response()?.status}
                        fallback={<StatusBadge variant="danger" label={failed() ? whyFailed(step()).title : 'No response'}/>}
                    >
                        <StatusBadge variant={statusVariant(response()!.status)} label={response()!.line}/>
                        <Text variant="code-sm" tone="muted">{formatTime(response()!.duration)}</Text>
                        <Text variant="code-sm" tone="muted">{formatSize(response()!.size)}</Text>
                    </Show>
                </div>
            </Bar>
            <Bar edge="bottom" class="px-3 py-2">
                <Tabs name={TABS} label="Step details" tabs={tabs()} value={section()} onChange={setSection}/>
            </Bar>
            {/* the Request tab fits its body into the height left; the others scroll as a whole */}
            <div id={panelId(TABS, section())} role="tabpanel" aria-label={section()} class={['min-h-0 flex-1 p-3', section() === Section.Request ? 'flex flex-col' : 'overflow-auto']}>
                <Show when={section() === Section.Tests}>
                    <Show when={step().failure}>
                        {(failure) => <Text as="p" tone="danger" select class="mb-3 break-words" data-menu={Menu.Text}>{failure()}</Text>}
                    </Show>
                    <Show
                        when={step().outcome?.pre || step().outcome?.tests}
                        fallback={<Show when={!step().failure}><Text as="p" tone="faint">{noTests()}</Text></Show>}
                    >
                        <Divided class="-m-3 flex flex-col">
                            <Show when={step().outcome?.pre}>{(result) => <Findings result={result()} title="Before request"/>}</Show>
                            {/* Test history keeps the tests of both scripts as one list */}
                            <Show when={step().outcome?.tests}>{(result) => <Findings result={result()} title={props.runner.kept ? 'Tests' : 'After response'} expectsTests/>}</Show>
                        </Divided>
                    </Show>
                </Show>
                <Show when={section() === Section.Body}>
                    <Show
                        when={body()}
                        fallback={<Text as="p" tone="faint">{missing() ?? 'No body.'}</Text>}
                    >
                        {(b) => <CodeEditor label="Response body" docKey={b().key} value={b().text} language={b().language} readOnly/>}
                    </Show>
                </Show>
                <Show when={section() === Section.Headers}>
                    <Show
                        when={response()?.headers?.length}
                        fallback={<Text as="p" tone="faint">{missing() ?? 'No headers.'}</Text>}
                    >
                        <ReadOnlyTable headings={['Key', 'Value']} rows={(response()?.headers ?? []).map((h) => ({name: h.key, value: h.value}))} menu={Menu.Text}/>
                    </Show>
                </Show>
                <Show when={section() === Section.Request && props.runner.kept}>
                    <Text as="p" tone="faint">The URL, headers and body sent are not kept in Test history.</Text>
                </Show>
                <Show when={section() === Section.Request && !props.runner.kept}>
                    <div class="flex min-h-0 flex-1 flex-col gap-3">
                        <Card surface="field" class="overflow-x-auto px-3 py-2 whitespace-nowrap">
                            <Text variant="code-sm" select data-menu={Menu.Text}>{row().method} {step().url ?? row().url}</Text>
                        </Card>
                        <Show when={sent()?.headers?.length}>
                            {/* many headers scroll on their own, so the body keeps its room */}
                            <div class="max-h-[40%] flex-none overflow-y-auto">
                                <ReadOnlyTable headings={['Header', 'Value']} rows={(sent()?.headers ?? []).map((h) => ({name: h.key, value: h.value}))} menu={Menu.Text}/>
                            </div>
                        </Show>
                        <SentBody id={props.runner.id} index={index()}/>
                        <Text as="p" variant="small" tone="faint">Headers and body as written; the URL with its variables filled.</Text>
                    </div>
                </Show>
            </div>
            {/* one line, even in a narrow pane: short labels, the whole of each in its tooltip */}
            <Bar edge="top" class="mt-auto flex flex-none items-center gap-2 px-4 py-3">
                <For each={[
                    {label: 'Open', title: 'Open the request in a tab', run: () => saved() && openSaved(saved()!)},
                    {label: 'Copy as cURL', title: 'Copy the request as a cURL command', run: () => saved() && void copySavedCurl(saved()!)},
                    {label: 'Re-send', title: 'Open the request and send it again', run: resend},
                ]}>
                    {(action) => <Button variant="outline" size="sm" regular title={action.title} disabled={!saved()} onClick={action.run}>{action.label}</Button>}
                </For>
            </Bar>
        </Card>
    );
}
