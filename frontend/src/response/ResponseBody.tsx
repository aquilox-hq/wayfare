import {Clipboard} from "@wailsio/runtime";
import {createEffect, createMemo, createSignal, Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {formatSize} from "../lib/format";
import {Bar, BodyPreview, toggleContextMenu, type MenuItem, Button, type CodeControls, CodeEditor, type CodeLanguage, HtmlPreview, Icon, IconName, Modal, Segmented, Text} from "../design-system";
import {EmptyResponse} from "./EmptyResponse";
import {isJsonType, prettify, previewKind} from "../lib/pretty";
import {bodySource, filterBody, indent, loadMore, loadUpTo, MAX_SHOWN, readOf, searchBody} from "./bodies";
import {BodyFilter, BodyFind} from "./BodyFind";
import {findIn, type Hits} from "../lib/find";
import {BodyPages, saveWholeBody} from "./BodyPages";
import {Menu} from "../shell/menus";
import {isFindKey, Key} from "../shell/shortcuts";
import {MenuIcon} from "../shell/menus";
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

/** How many frames a hit waits for the editor to be given the text that holds it. */
const REVEAL_TRIES = 10;

/** Scrolls to text in the editor once it holds it: its text is given to it a frame after it is read. */
function revealSoon(editor: CodeControls | undefined, from: number, to: number) {
    let tries = 0;
    const attempt = () => {
        if (editor?.reveal(from, to) || ++tries > REVEAL_TRIES) return;
        requestAnimationFrame(attempt);
    };
    attempt();
}

/** The length of a text in UTF-8 bytes, as Go counts a body. */
const byteLength = (text: string) => new TextEncoder().encode(text).length;

/** Copies the body as it is shown, in the full-screen view's bar; the tick says it is done. */
function CopyBody(props: {response: HttpResponse; text: string}) {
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
        <Button variant="ghost" size="sm" title={label()} onClick={copy}>
            <Show when={copied()} fallback="Copy"><span class="motion-safe:animate-fade">Copied</span></Show>
        </Button>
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
                        <CopyBody response={props.response} text={props.text}/>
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
    // A JSONPath filter's result, shown in place of the body until it is cleared;
    // it belongs to the response it was made from.
    const [filtered, setFiltered] = createSignal<{bodyId: string; text: string}>();
    const filteredText = () => (filtered()?.bodyId === props.response.bodyId ? filtered()?.text : undefined);
    // until Go's copy is ready, or if it cannot be made, the body as it was sent
    const text = () => filteredText() ?? indented()?.text ?? kept().raw?.text ?? props.response.body;
    const showingPretty = () => view() === View.Pretty && indentedByGo() && !!kept().pretty;
    const more = (all: boolean) => loadMore(props.response, showingPretty(), all);
    // Raw is plain for every type. In Pretty, a JSON type is coloured even when a
    // mistake keeps it from being indented.
    const language = (): CodeLanguage =>
        filteredText() !== undefined ? 'json' : indented()?.language ?? (view() === View.Pretty && isJson(props.response) ? 'json' : 'text');
    const [full, setFull] = createSignal(false);
    const [finding, setFinding] = createSignal(false);
    const [filtering, setFiltering] = createSignal(false);
    let editor: CodeControls | undefined;
    // ⌘F from the body opens the find box, or puts the focus back in it: each press is a new number
    const [findPressed, setFindPressed] = createSignal(0);
    const openFind = () => {
        setFinding(true);
        setFindPressed((n) => n + 1);
    };
    const closeFind = () => {
        setFinding(false);
        // the box had the focus, or the text did: either way it goes back to the text
        editor?.focus();
    };
    const onBodyKey = (e: KeyboardEvent) => {
        if (e.key === 'Escape' && finding()) {
            e.preventDefault();
            closeFind();
        } else if (isFindKey(e) && view() !== View.Preview) {
            e.preventDefault();
            openFind();
        }
    };
    // the body bar's menu: what is done with the body
    const bodyActions = (): MenuItem[] => [
        {
            label: 'Find in body', icon: IconName.Search, shortcut: Key.Find,
            // a picture or PDF has nothing to find; an HTML page's Preview gives way to its text
            disabled: view() === View.Preview && !!drawnKind(props.response),
            run: () => {
                if (view() === View.Preview) setView(views()[0]);
                openFind();
            },
        },
        {label: props.response.truncated ? 'Copy shown body' : 'Copy body', icon: MenuIcon.copy, run: () => void Clipboard.SetText(text())},
        ...(props.response.bodyId ? [{label: 'Save body…', icon: IconName.Save, run: () => void saveWholeBody(props.response)}] : []),
    ];
    // Go searches the whole body when only part of it is here, and what is shown
    // is that file: as sent, or Go's indented copy. Anything else shown is all in
    // memory, and is searched here: a small body, a filter's result, or a body
    // indented here.
    const searchedByGo = () =>
        props.response.truncated && filteredText() === undefined && (view() === View.Raw || showingPretty());
    const search = async (query: string): Promise<Hits> => {
        if (!searchedByGo()) return findIn(text(), query);
        const found = await searchBody(props.response, showingPretty(), query);
        const length = byteLength(query);
        return {hits: (found.matches ?? []).map((m) => ({at: m.at, line: m.line, text: m.text, end: m.offset + length})), more: found.more};
    };
    // The hits marked in the body; marked again as more of it is read.
    const [marked, setMarked] = createSignal<{hits: Hits; current: number; length: number}>({hits: {hits: [], more: false}, current: -1, length: 0});
    createEffect(
        () => ({...marked(), shown: text().length}),
        (m) => editor?.mark(m.hits.hits.map((h) => ({from: h.at, to: h.at + m.length})), m.current),
    );
    const show = async (hits: Hits, current: number, query: string) => {
        const hit = hits.hits[current];
        if (!hit) return;
        if (hit.end !== undefined && !(await loadUpTo(props.response, showingPretty(), hit.end))) {
            throw new Error(hit.end > MAX_SHOWN
                ? `this match is past the ${formatSize(MAX_SHOWN)} the editor shows; save the body to read it`
                : 'could not read the body up to this match');
        }
        revealSoon(editor, hit.at, hit.at + query.length);
    };
    const canFilter = () => isJson(props.response) && !!props.response.bodyId;
    /** Opens or closes the filter bar; closed, the body comes back. */
    const closeFilter = (open: boolean) => {
        setFiltering(open);
        if (!open) setFiltered(undefined);
    };
    const filter = async (path: string) => {
        const id = props.response.bodyId;
        if (!path || !id) {
            setFiltered(undefined);
            return;
        }
        const result = await filterBody(props.response, path);
        setFiltered({bodyId: id, text: result});
    };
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
                        <Show when={view() !== View.Preview}>
                            <Show when={canFilter()}>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    aria-label="Filter using JSONPath"
                                    title="Filter using JSONPath"
                                    aria-pressed={filtering() ? 'true' : 'false'}
                                    onClick={() => closeFilter(!filtering())}
                                >
                                    <Icon name={IconName.Filter} size="sm"/>
                                </Button>
                            </Show>
                        </Show>
                        <Segmented name="response-view" label="Body view" value={view()} options={views()} grouped onChange={setView}/>
                        <Button variant="ghost" size="icon" aria-label="Full screen" title="Full screen" aria-haspopup="dialog" onClick={() => setFull(true)}>
                            <Icon name={IconName.Expand} size="sm"/>
                        </Button>
                        <Button
                            variant="ghost"
                            size="icon"
                            aria-label="Body actions"
                            title="Body actions"
                            aria-haspopup="menu"
                            onClick={(e) => toggleContextMenu(e.currentTarget, bodyActions())}
                        >
                            <Icon name={IconName.Menu} size="sm"/>
                        </Button>
                    </div>
                </Bar>
                {/* ⌘F works with the focus in the body or its find box, not elsewhere in the window */}
                {/* biome-ignore lint/a11y/noStaticElementInteractions: it only hears ⌘F rising from the editor and the find field inside it, which take the focus themselves */}
                <div class={['relative min-h-30 flex-1', entrance()]} style={after(0.33)} onKeyDown={onBodyKey}>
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
                                    controls={(controls) => { editor = controls; }}
                                />
                            </div>
                        }
                    >
                        <Preview response={props.response}/>
                    </Show>
                    <Show when={finding() && view() !== View.Preview}>
                        <BodyFind
                            source={`${props.response.bodyId}:${view()}:${showingPretty()}:${filteredText() !== undefined}`}
                            focus={findPressed()}
                            search={search}
                            onFound={(hits, current, query) => setMarked({hits, current, length: query.length})}
                            show={show}
                            onClose={closeFind}
                        />
                    </Show>
                    {/* over the foot of the body: how much of it is shown, and Load more */}
                    <Show when={filteredText() === undefined && (props.response.stopped || (props.response.truncated && !(view() === View.Preview && drawnKind(props.response))))}>
                        <BodyPages
                            response={props.response}
                            pages={showingPretty() ? kept().pretty : kept().raw}
                            size={showingPretty() ? kept().pretty!.size : props.response.size}
                            onMore={more}
                        />
                    </Show>
                </div>
                <Show when={filtering() && canFilter() && view() !== View.Preview}>
                    <BodyFilter filter={filter} filtered={filteredText() !== undefined} onClose={() => closeFilter(false)}/>
                </Show>
                <FullBody response={props.response} text={text()} language={language()} view={view()} views={views()} onView={setView} open={full()} onClose={() => setFull(false)}/>
            </Show>
        </>
    );
}
