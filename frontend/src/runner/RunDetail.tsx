import {createMemo, createSignal, For, Show} from "solid-js";
import {State} from "../../bindings/wayfare/internal/core/runner";
import {Button, CodeEditor, Icon, IconName, MethodTag, panelId, ReadOnlyTable, StatusBadge, Tabs} from "../design-system";
import {library} from "../collections/collections";
import {formatSize, formatTime, statusVariant} from "../lib/format";
import {prettify} from "../lib/pretty";
import {Menu} from "../shell/menus";
import {countVariant, testCount, whyFailed} from "./results";
import {type Runner, sentRequest} from "./runner";
import {copySavedCurl} from "../request/curl";
import {openSaved, send} from "../request/store";
import {mediaType} from "../response/ResponseBody";
import {Findings} from "../response/ResponseTests";
import {SentBody} from "./SentBody";

enum Section {
    Tests = 'tests',
    Body = 'body',
    Headers = 'headers',
    Request = 'request',
}

const TABS = 'run-detail';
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
    const body = createMemo(() => {
        const r = response();
        if (!r?.body) return undefined;
        const pretty = prettify(r.body, mediaType(r));
        return {text: pretty?.text ?? r.body, language: pretty?.language ?? 'text', key: ++docKeys};
    });
    const tabs = () => [
        {id: Section.Tests, label: 'Tests', count: tests().total ? `${tests().passed}/${tests().total}` : undefined,
            status: tests().total ? {variant: countVariant(tests()), label: countVariant(tests()) === 'success' ? 'All tests passed' : 'Tests failed'} : undefined},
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

    // its text is softer than the main text: a pane read at length beside the table
    return (
        <section class="flex min-h-[280px] flex-1 flex-col overflow-hidden rounded-md border border-border bg-surface text-foreground/80" aria-labelledby="run-detail-name">
            <div class="flex flex-col gap-1.5 border-b border-border px-4 py-3">
                <div class="flex min-w-0 items-center gap-2">
                    <MethodTag method={row().method}/>
                    <h2 id="run-detail-name" class="min-w-0 flex-1 truncate type-subtitle">{row().name}</h2>
                    <span class="flex-none type-small text-faint">Request {props.at + 1}</span>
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
                        <span class="type-code-sm text-muted">{formatTime(response()!.duration)}</span>
                        <span class="type-code-sm text-muted">{formatSize(response()!.size)}</span>
                    </Show>
                </div>
            </div>
            <div class="border-b border-border px-3 py-2">
                <Tabs name={TABS} label="Step details" tabs={tabs()} value={section()} onChange={setSection}/>
            </div>
            {/* the Request tab fits its body into the height left; the others scroll as a whole */}
            <div id={panelId(TABS, section())} role="tabpanel" aria-label={section()} class={['min-h-0 flex-1 p-3', section() === Section.Request ? 'flex flex-col' : 'overflow-auto']}>
                <Show when={section() === Section.Tests}>
                    <Show
                        when={step().outcome?.pre || step().outcome?.tests}
                        fallback={<p class="text-faint">{step().error ?? (step().outcome?.response.failure ? whyFailed(step()).detail : 'This request has no scripts.')}</p>}
                    >
                        <div class="-m-3 flex flex-col divide-y divide-border">
                            <Show when={step().outcome?.pre}>{(result) => <Findings result={result()} title="Before request"/>}</Show>
                            <Show when={step().outcome?.tests}>{(result) => <Findings result={result()} title="After response" expectsTests/>}</Show>
                        </div>
                    </Show>
                </Show>
                <Show when={section() === Section.Body}>
                    <Show
                        when={body()}
                        fallback={<p class="text-faint">{response()?.status && !props.runner.keepResponses ? 'Responses were not kept for this run.' : 'No body.'}</p>}
                    >
                        {(b) => <CodeEditor label="Response body" docKey={b().key} value={b().text} language={b().language} readOnly/>}
                    </Show>
                </Show>
                <Show when={section() === Section.Headers}>
                    <Show
                        when={response()?.headers?.length}
                        fallback={<p class="text-faint">{response()?.status && !props.runner.keepResponses ? 'Responses were not kept for this run.' : 'No headers.'}</p>}
                    >
                        <ReadOnlyTable headings={['Key', 'Value']} rows={(response()?.headers ?? []).map((h) => ({name: h.key, value: h.value}))} menu={Menu.Text}/>
                    </Show>
                </Show>
                <Show when={section() === Section.Request}>
                    <div class="flex min-h-0 flex-1 flex-col gap-3">
                        <div class="overflow-x-auto rounded-md border border-border bg-field px-2.5 py-1.5 type-code-sm whitespace-nowrap select-text" data-menu={Menu.Text}>
                            {row().method} {step().url ?? row().url}
                        </div>
                        <Show when={sent()?.headers?.length}>
                            {/* many headers scroll on their own, so the body keeps its room */}
                            <div class="max-h-[40%] flex-none overflow-y-auto">
                                <ReadOnlyTable headings={['Header', 'Value']} rows={(sent()?.headers ?? []).map((h) => ({name: h.key, value: h.value}))} menu={Menu.Text}/>
                            </div>
                        </Show>
                        <SentBody id={props.runner.id} index={index()}/>
                        <p class="type-small text-faint">Headers and body as written; the URL with its variables filled.</p>
                    </div>
                </Show>
            </div>
            {/* one line, even in a narrow pane: short labels, the whole of each in its tooltip */}
            <div class="mt-auto flex flex-none items-center gap-2 border-t border-border bg-surface px-4 py-2.5">
                <For each={[
                    {label: 'Open', title: 'Open the request in a tab', run: () => saved() && openSaved(saved()!)},
                    {label: 'Copy as cURL', title: 'Copy the request as a cURL command', run: () => saved() && void copySavedCurl(saved()!)},
                    {label: 'Re-send', title: 'Open the request and send it again', run: resend},
                ]}>
                    {(action) => <Button variant="outline" size="sm" regular title={action.title} disabled={!saved()} onClick={action.run}>{action.label}</Button>}
                </For>
            </div>
        </section>
    );
}
