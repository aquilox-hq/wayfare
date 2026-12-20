import {Clipboard} from "@wailsio/runtime";
import {createEffect, createMemo, createSignal, Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Form} from "../../bindings/wayfare/internal/services/bodies";
import {Bar, Button, type CodeControls, CodeEditor, Icon, IconName, type MenuItem, Segmented, Text, toggleContextMenu} from "../design-system";
import {findIn, type Hits} from "../lib/find";
import {breakLongLines} from "../lib/lines";
import {active} from "../request/store";
import {Menu, MenuIcon} from "../shell/menus";
import {Key} from "../shell/shortcuts";
import {filterBody, readAll, readOf} from "./bodies";
import {BodyDrawing} from "./BodyDrawing";
import {BodyFilter, BodyFind, createFinder, type Finder} from "./BodyFind";
import {BodyPages, saveWholeBody} from "./BodyPages";
import {drawnKind, isJson, formOf, mediaType, prettyHere, rawText, searchNote, shownBody, View, viewsOf} from "./bodyView";
import {EmptyResponse} from "./EmptyResponse";
import {FullBody} from "./FullBody";
import {TimingChart, TIMING_DONE, TIMING_ID} from "./TimingChart";

export function ResponseBody(props: {response: HttpResponse; fresh: boolean; timingOpen: boolean; onToggleTiming: () => void}) {
    const [picked, setView] = createSignal(View.Pretty);
    const views = () => viewsOf(props.response);
    // A choice made for another response may not be on offer for this one.
    const view = () => (views().includes(picked()) ? picked() : views()[0]);
    const read = () => readOf(props.response);
    // the form of the body the view reads from Go, if it reads one
    const form = () => formOf(view(), props.response);
    // A body shown in part is read whole, up to its LIMIT, as soon as it is
    // shown: its start is there at once, and the rest follows, which the badge
    // says. After a failure it waits, saying why, for Try again.
    createEffect(
        () => {
            const f = form();
            return f && !read().errors?.[f] ? `${props.response.bodyId}:${f}` : undefined;
        },
        (key) => {
            const f = form();
            if (key && f) void readAll(props.response, f);
        },
    );

    // A JSONPath filter's result, shown in place of the body until it is cleared;
    // it belongs to the response it was made from.
    const [filtered, setFiltered] = createSignal<{bodyId: string; path: string; text: string}>();
    const applied = () => (filtered()?.bodyId === props.response.bodyId ? filtered() : undefined);
    const filteredText = () => applied()?.text;
    // Pretty of a type indented here; worked out only for Pretty, as it is the slow part
    const here = createMemo(() => (view() === View.Pretty && form() !== Form.FormPretty ? prettyHere(props.response, read()) : undefined));
    const shown = createMemo(() => shownBody(view(), props.response, read(), filteredText(), here()));
    // what the editor draws: the text, with a line too long for it broken into rows
    const drawn = createMemo(() => breakLongLines(shown().text));
    const html = () => rawText(props.response, read());

    const [full, setFull] = createSignal(false);
    const [filtering, setFiltering] = createSignal(false);
    // the pane's editor, and the full-screen view's while it is open; each has its own find box
    let editor: CodeControls | undefined;
    let fullEditor: CodeControls | undefined;
    const canFind = () => view() !== View.Preview;
    const paneFinder = createFinder(() => editor, drawn, canFind);
    const fullFinder = createFinder(() => fullEditor, drawn, canFind);
    // the body bar's menu: what is done with the body
    const bodyActions = (): MenuItem[] => [
        {
            label: 'Find in body', icon: IconName.Search, shortcut: Key.Find,
            // a drawing has nothing to find: an HTML page gives way to its text, a picture or PDF to its hex
            disabled: view() === View.Preview && !!drawnKind(props.response) && !views().includes(View.Hex),
            run: () => {
                if (view() === View.Preview) setView(drawnKind(props.response) ? View.Hex : views()[0]);
                paneFinder.open();
            },
        },
        {label: shown().partial ? 'Copy shown body' : 'Copy body', icon: MenuIcon.copy, run: () => void Clipboard.SetText(shown().text)},
        ...(props.response.bodyId ? [{label: 'Save body…', icon: IconName.Save, run: () => void saveWholeBody(props.response)}] : []),
    ];
    // Find looks through what the editor is given: the body as far as it is read.
    const search = (query: string): Hits => findIn(shown().text, query);
    const note = () => searchNote(view(), props.response, read(), shown());
    const show = (finder: Finder) => (hits: Hits, current: number, query: string) => {
        const hit = hits.hits[current];
        if (hit) finder.reveal(hit.at, hit.at + query.length);
    };
    const canFilter = () => isJson(props.response) && !!props.response.bodyId;
    /**
     * What a search looks through: when it changes, an open search starts again.
     * It changes when another text takes the place of this one (another view,
     * Go's indented copy arriving, another filter), not when more is read.
     */
    const findSource = () => `${props.response.bodyId}:${view()}:${form() === Form.FormPretty && !!read().pretty}:${applied()?.path}`;
    /** Opens or closes the filter bar; closed, the body comes back. */
    const openFilter = (open: boolean) => {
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
        setFiltered({bodyId: id, path, text: result});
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
                                    onClick={() => openFilter(!filtering())}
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
                <div class={['relative min-h-30 flex-1', entrance()]} style={after(0.33)} onKeyDown={(e) => paneFinder.onKey(e)}>
                    <Show
                        when={view() === View.Preview}
                        fallback={
                            <div class="h-full" data-menu={Menu.Response}>
                                <CodeEditor
                                    class="h-full"
                                    label="Response body"
                                    readOnly
                                    docKey={active().id}
                                    value={drawn().text}
                                    language={shown().language}
                                    controls={(controls) => { editor = controls; }}
                                />
                            </div>
                        }
                    >
                        <BodyDrawing response={props.response} html={html()}/>
                    </Show>
                    <Show when={paneFinder.finding() && view() !== View.Preview}>
                        <BodyFind
                            source={findSource()}
                            length={shown().text.length}
                            note={note()}
                            focus={paneFinder.pressed()}
                            search={search}
                            onFound={paneFinder.onFound}
                            show={show(paneFinder)}
                            onClose={paneFinder.close}
                        />
                    </Show>
                    {/* over the foot of the body: the rest being read, or how much is shown */}
                    <Show when={filteredText() === undefined && form()}>
                        {(f) => <BodyPages response={props.response} form={f()}/>}
                    </Show>
                </div>
                <Show when={filtering() && canFilter() && view() !== View.Preview}>
                    <BodyFilter filter={filter} filtered={filteredText() !== undefined} onClose={() => openFilter(false)}/>
                </Show>
                <FullBody
                    response={props.response}
                    shown={shown()}
                    drawn={drawn().text}
                    html={html()}
                    view={view()}
                    views={views()}
                    onView={setView}
                    open={full()}
                    onClose={() => setFull(false)}
                    finder={fullFinder}
                    source={findSource()}
                    note={note()}
                    search={search}
                    show={show(fullFinder)}
                    canFilter={canFilter()}
                    filtering={filtering()}
                    onFiltering={openFilter}
                    filter={filter}
                    filtered={filteredText() !== undefined}
                    onEditor={(controls) => { fullEditor = controls; }}
                />
            </Show>
        </>
    );
}
