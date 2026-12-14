import {createSignal, Show} from "solid-js";
import {Icon, IconName, panelId, StatusBadge, Tabs} from "../../design-system";
import {formatSize, formatTime, statusVariant} from "../../lib/format";
import {Menu} from "../../menus";
import {settings} from "../../settings";
import {active, isUnsent, justAnswered} from "../../store";
import {EmptyResponse} from "./EmptyResponse";
import {ResponseBody} from "./ResponseBody";
import {ResponseCookies} from "./ResponseCookies";
import {ResponseHeaders} from "./ResponseHeaders";
import {ResponseTests, testCount, testStatus} from "./ResponseTests";
import {SendFailure} from "./SendFailure";
import {TimingChart} from "./TimingChart";

enum Section {
    Body = 'body',
    Headers = 'headers',
    Cookies = 'cookies',
    Tests = 'tests',
}

const TABS = 'response';

export function ResponsePane() {
    const [section, setSection] = createSignal(Section.Body);
    // Kept here so that it lasts from one response to the next.
    const [timingOpen, setTimingOpen] = createSignal(true);
    const fresh = () => justAnswered() === active().id;

    return (
        <section class="relative flex min-h-0 flex-col border-l border-border bg-well" aria-label="Response">
            <Show when={active().sending}>
                {/* a line along the top while waiting; the words below say the same */}
                <div class="pointer-events-none absolute inset-x-0 top-0 h-0.5 overflow-hidden motion-safe:animate-fade-late motion-reduce:hidden" aria-hidden="true">
                    <div class="h-full w-1/3 bg-accent motion-safe:animate-progress"/>
                </div>
            </Show>
            <div class="flex min-h-[34px] flex-none flex-wrap items-center justify-between gap-2 border-b border-border bg-surface/15 px-3 py-0.5">
                <div class="flex items-center gap-4 whitespace-nowrap type-code text-muted select-text" role="status" data-menu={Menu.Text}>
                    <Show when={active().response}>
                        {(response) => (
                            <div class={['flex items-center gap-4', {'motion-safe:animate-fade': fresh()}]}>
                                <StatusBadge variant={statusVariant(response().status)} label={response().line}/>
                                <span>{formatTime(response().duration)}</span>
                                <span>{formatSize(response().size)}</span>
                                <Show when={response().attempts > 1}>
                                    <span>{response().attempts} attempts</span>
                                </Show>
                            </div>
                        )}
                    </Show>
                </div>
                <Tabs
                    name={TABS}
                    label="Response sections"
                    value={section()}
                    onChange={setSection}
                    tabs={[
                        {id: Section.Body, label: 'Body'},
                        {id: Section.Headers, label: 'Headers', count: String(active().response?.headers?.length || '')},
                        {id: Section.Cookies, label: 'Cookies', count: String(active().response?.cookies?.length || '')},
                        {id: Section.Tests, label: 'Tests', count: testCount(), status: testStatus()},
                    ]}
                />
            </div>
            <div id={panelId(TABS, Section.Body)} role="tabpanel" class="flex min-h-0 flex-1 flex-col overflow-auto" hidden={section() !== Section.Body}>
                <Show
                    when={active().response}
                    fallback={
                        <Show when={!active().failure} fallback={<SendFailure failure={active().failure!}/>}>
                            <Show when={active().sending && settings().showTiming && timingOpen()}>
                                {/* the rows to be filled in, held back so that a quick answer does not flash them */}
                                <TimingChart class="motion-safe:animate-fade-late"/>
                            </Show>
                            <EmptyResponse icon={isUnsent(active())}>
                                <p class="flex max-w-full items-center gap-2 text-center break-words text-faint select-text" data-menu={Menu.Text}>
                                    <Show when={active().sending}>
                                        <Icon name={IconName.Spinner} class="motion-safe:animate-spin motion-reduce:hidden"/>
                                    </Show>
                                    {active().note}
                                </p>
                            </EmptyResponse>
                        </Show>
                    }
                >
                    {(response) => <ResponseBody response={response()} fresh={fresh()} timingOpen={timingOpen()} onToggleTiming={() => setTimingOpen((open) => !open)}/>}
                </Show>
            </div>
            <div id={panelId(TABS, Section.Headers)} role="tabpanel" class="flex min-h-0 flex-1 flex-col overflow-auto p-3" hidden={section() !== Section.Headers}>
                <Show when={active().response?.headers?.length} fallback={<p class="m-auto text-faint">No response headers to show.</p>}>
                    <ResponseHeaders headers={active().response?.headers ?? []}/>
                </Show>
            </div>
            <div id={panelId(TABS, Section.Cookies)} role="tabpanel" class="flex min-h-0 flex-1 flex-col overflow-auto p-3" hidden={section() !== Section.Cookies}>
                <Show
                    when={active().response?.cookies?.length}
                    fallback={<p class="m-auto text-faint">{active().response ? 'This response set no cookies.' : 'No cookies to show.'}</p>}
                >
                    <ResponseCookies cookies={active().response?.cookies ?? []}/>
                </Show>
            </div>
            <div id={panelId(TABS, Section.Tests)} role="tabpanel" class="flex min-h-0 flex-1 flex-col overflow-auto p-3" hidden={section() !== Section.Tests}>
                <ResponseTests/>
            </div>
        </section>
    );
}
