import {Clipboard} from "@wailsio/runtime";
import {createEffect, createMemo, createSignal, Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {formatSize} from "../lib/format";
import {Bar, BodyPreview, Button, type CodeControls, CodeEditor, type CodeLanguage, HtmlPreview, Icon, IconName, Modal, Segmented, Text} from "../design-system";
import {EmptyResponse} from "./EmptyResponse";
import {isJsonType, prettify, previewKind} from "../lib/pretty";
import {bodySource, indent, loadMore, readOf} from "./bodies";
import {BodyPages, SaveBody} from "./BodyPages";
import {Menu} from "../shell/menus";
import {CONTENT_TYPE} from "../request/outgoing";
import {active} from "../request/store";
import {TimingChart, TIMING_DONE, TIMING_ID} from "./TimingChart";

/** The Content-Type without its parameters, such as the charset. */
export const mediaType = (response: HttpResponse) =>
    response.headers?.find((h) => h.key === CONTENT_TYPE)?.value.split(';')[0].trim() ?? '';

const isJson = (response: HttpResponse) => isJsonType(mediaType(response));

/** A picture or a PDF, which is drawn rather than read. */
const drawnKind = (response: HttpResponse) => previewKind(mediaType(response));

/** The views a response offers; the first is the one it opens in. A picture or a PDF opens drawn: its text is unreadable. */
const viewsOf = (response: HttpResponse) => {
    if (drawnKind(response)) return [View.Preview, View.Raw];
    return mediaType(response).includes('html') ? [View.Pretty, View.Raw, View.Preview] : [View.Pretty, View.Raw];
};

/** The body drawn: an HTML page, or a picture or PDF from the copy the app keeps. */
function Preview(props: {response: HttpResponse}) {
    return (
        <Show
            when={drawnKind(props.response)}
            fallback={<HtmlPreview html={props.response.body} url={props.response.url}/>}
        >
            {(kind) => (
                <Show
                    when={bodySource(props.response)}
                    fallback={<Text as="p" tone="muted" class="p-3">This body was not kept, so it cannot be drawn.</Text>}
                >
                    {(src) => <BodyPreview kind={kind()} src={src()}/>}
                </Show>
            )}
        </Show>
    );
}

/** The ways a body can be shown: indented, as the server sent it, or drawn as a page. */
enum View {
    Pretty = 'Pretty',
    Raw = 'Raw',
    Preview = 'Preview',
}

const COPIED_FOR = 1500; // ms the tick stays

/** Copies the body as it is shown. An icon, or words where there is room for them. */
function CopyBody(props: {response: HttpResponse; text: string; words?: boolean}) {
    const [copied, setCopied] = createSignal(false);
    let timer: number | undefined;
    const label = () => (copied() ? 'Copied' : props.response.truncated ? 'Copy shown body' : 'Copy body');

    const copy = async () => {
        await Clipboard.SetText(props.text);
        setCopied(true);
        clearTimeout(timer);
        timer = setTimeout(() => setCopied(false), COPIED_FOR);
    };

    return (
        <Show
            when={props.words}
            fallback={
                <Button variant="ghost" size="icon" aria-label={label()} title={label()} onClick={copy}>
                    <Icon name={copied() ? IconName.Check : IconName.Copy} size="sm" class={{'motion-safe:animate-fade': copied()}}/>
                </Button>
            }
        >
            <Button variant="ghost" size="sm" title={label()} onClick={copy}>
                <Show when={copied()} fallback="Copy"><span class="motion-safe:animate-fade">Copied</span></Show>
            </Button>
        </Show>
    );
}

/** The body over the whole window, with room to look through it. */
function FullBody(props: {
    response: HttpResponse;
    text: string;
    language: CodeLanguage;
    view: View;
    views: View[];
    onView: (view: View) => void;
    open: boolean;
    onClose: () => void;
}) {
    let editor: CodeControls | undefined;

    return (
        <Modal title="Response body" size="full" open={props.open} onClose={props.onClose}>
            {/* built only while open, so a large body is not drawn twice */}
            <Show when={props.open}>
                <Bar edge="bottom" class="flex h-bar flex-none items-center justify-between gap-2 px-4">
                    <Text as="p" variant="code-sm" tone="muted" select class="min-w-0 truncate">
                        {mediaType(props.response)} · {formatSize(props.response.size)}
                        <Show when={props.response.truncated}><Text tone="warning"> · only the start is shown</Text></Show>
                    </Text>
                    <div class="flex flex-none items-center gap-1">
                        <Show when={props.language === 'json' && props.view !== View.Preview}>
                            <Button variant="ghost" size="sm" onClick={() => editor?.collapse()}>Collapse all</Button>
                            <Button variant="ghost" size="sm" onClick={() => editor?.expand()}>Expand all</Button>
                        </Show>
                        <Segmented name="response-view-full" label="Body view" value={props.view} options={props.views} grouped onChange={props.onView}/>
                        <CopyBody response={props.response} text={props.text} words/>
                    </div>
                </Bar>
                <Bar edge="none" surface="well" class="min-h-0 flex-1">
                    <Show
                        when={props.view === View.Preview}
                        fallback={
                            <CodeEditor
                                class="h-full"
                                label="Response body, full screen"
                                readOnly
                                docKey={active().id}
                                value={props.text}
                                language={props.language}
                                controls={(controls) => { editor = controls; }}
                            />
                        }
                    >
                        <Preview response={props.response}/>
                    </Show>
                </Bar>
            </Show>
        </Modal>
    );
}

export function ResponseBody(props: {response: HttpResponse; fresh: boolean; timingOpen: boolean; onToggleTiming: () => void}) {
    const [picked, setView] = createSignal(View.Pretty);
    const views = () => viewsOf(props.response);
    // A choice made for another response may not be on offer for this one.
    const view = () => (views().includes(picked()) ? picked() : views()[0]);
    const kept = () => readOf(props.response);
    // JSON longer than its first page is indented by Go, as a copy read in pages:
    // the first page alone is not valid JSON, and the whole may be too big for here.
    const indentedByGo = () => props.response.truncated && !!props.response.bodyId && isJson(props.response);
    const pretty = createMemo(() => (indentedByGo() ? undefined : prettify(props.response.body, mediaType(props.response))));
    createEffect(
        () => (view() === View.Pretty && indentedByGo() ? props.response : undefined),
        (response) => { if (response) void indent(response); },
    );
    const indented = () => {
        if (view() !== View.Pretty) return undefined;
        if (!indentedByGo()) return pretty();
        const copy = kept().pretty;
        return copy ? {text: copy.text, language: 'json' as const} : undefined;
    };
    // until Go's copy is ready, or if it cannot be made, the body as it was sent
    const text = () => indented()?.text ?? kept().raw?.text ?? props.response.body;
    const showingPretty = () => view() === View.Pretty && indentedByGo() && !!kept().pretty;
    const more = (all: boolean) => loadMore(props.response, showingPretty(), all);
    // Raw is plain for every type. In Pretty, a JSON type is coloured even when a
    // mistake keeps it from being indented.
    const language = (): CodeLanguage =>
        indented()?.language ?? (view() === View.Pretty && isJson(props.response) ? 'json' : 'text');
    const [full, setFull] = createSignal(false);
    // The button is in the body's bar, so with no body the chart stays.
    const timingHidden = () => !props.timingOpen && props.response.body !== '';
    const toggleLabel = () => (props.timingOpen ? 'Hide timing' : 'Show timing');
    // the body follows the status line in, and waits for the timing chart if that is showing;
    // will-change gives it a layer of its own, so that the fade is not repainted at every frame
    const entrance = () => (props.fresh ? 'motion-safe:animate-reveal motion-safe:will-change-[opacity]' : '');
    // one more in the chart's run: the bar, then the body a third of a beat behind it
    const after = (step = 0) => (props.fresh ? {'animation-delay': `calc(${timingHidden() ? '0ms' : TIMING_DONE} + var(--motion) * ${step})`} : {});

    return (
        <>
            <TimingChart response={props.response} fresh={props.fresh} hidden={timingHidden()}/>
            <Show
                when={props.response.body}
                fallback={
                    <EmptyResponse icon class={entrance()} style={after()}>
                        <Text as="p" tone="faint" class="text-center">The response has no body.</Text>
                    </EmptyResponse>
                }
            >
                <Bar edge="bottom" class={['flex h-9 flex-none items-center justify-between gap-2 px-3', entrance()]} style={after()}>
                    <div class="flex min-w-0 items-center gap-2">
                        <Button
                            variant="ghost"
                            size="icon"
                            class="-ml-1 flex-none"
                            aria-label={toggleLabel()}
                            title={toggleLabel()}
                            aria-expanded={props.timingOpen ? 'true' : 'false'}
                            aria-controls={TIMING_ID}
                            onClick={() => props.onToggleTiming()}
                        >
                            {/* the chart is above: up puts it away, down brings it back */}
                            <Icon name={IconName.CaretDown} size="sm" class={{'rotate-180': props.timingOpen}}/>
                        </Button>
                        <Text as="h2" variant="label" tone="muted" class="flex-none">Body data</Text>
                        <Text as="code" variant="code-sm" tone="faint" class="truncate" data-menu={Menu.Text}>{mediaType(props.response)}</Text>
                    </div>
                    <div class="flex flex-none items-center gap-1">
                        <Segmented name="response-view" label="Body view" value={view()} options={views()} grouped onChange={setView}/>
                        <CopyBody response={props.response} text={text()}/>
                        <SaveBody response={props.response}/>
                        <Button variant="ghost" size="icon" aria-label="Full screen" title="Full screen" aria-haspopup="dialog" onClick={() => setFull(true)}>
                            <Icon name={IconName.Expand} size="sm"/>
                        </Button>
                    </div>
                </Bar>
                <div class={['relative min-h-30 flex-1', entrance()]} style={after(0.33)}>
                    <Show
                        when={view() === View.Preview}
                        fallback={
                            <div class="h-full" data-menu={Menu.Response}>
                                <CodeEditor
                                    class="h-full"
                                    label="Response body"
                                    readOnly
                                    docKey={active().id}
                                    value={text()}
                                    language={language()}
                                />
                            </div>
                        }
                    >
                        <Preview response={props.response}/>
                    </Show>
                    {/* over the foot of the body: how much of it is shown, and Load more */}
                    <Show when={props.response.stopped || (props.response.truncated && !(view() === View.Preview && drawnKind(props.response)))}>
                        <BodyPages
                            response={props.response}
                            pages={showingPretty() ? kept().pretty : kept().raw}
                            size={showingPretty() ? kept().pretty!.size : props.response.size}
                            onMore={more}
                        />
                    </Show>
                </div>
                <FullBody response={props.response} text={text()} language={language()} view={view()} views={views()} onView={setView} open={full()} onClose={() => setFull(false)}/>
            </Show>
        </>
    );
}
