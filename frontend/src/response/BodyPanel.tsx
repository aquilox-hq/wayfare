import {Clipboard} from "@wailsio/runtime";
import type {JSX} from "@solidjs/web";
import {Show} from "solid-js";
import {Bar, Button, type CodeControls, CodeEditor, Icon, IconName, type MenuItem, Segmented, toggleContextMenu} from "../design-system";
import type {Hits} from "../lib/find";
import {active} from "../request/store";
import {Menu, MenuIcon} from "../shell/menus";
import {Key} from "../shell/shortcuts";
import {BodyDrawing} from "./BodyDrawing";
import {BodyFilter, BodyFind, createFinder} from "./BodyFind";
import {BodyPages, saveWholeBody} from "./BodyPages";
import type {BodyState} from "./bodyState";
import {isDrawn, View} from "./bodyView";

/**
 * A response's body with its bar, find box and filter: what the pane shows, and
 * the full-screen view over the whole window.
 */
export function BodyPanel(props: {
    body: BodyState;
    /** Over the whole window: it can fold JSON, and has no button to go there. */
    full?: boolean;
    /** The start of the bar, which says what this is. */
    lead: JSX.Element;
    onFullScreen?: () => void;
    /** How the bar and the body come in, when the response has just arrived. */
    entrance?: string;
    delay?: (step?: number) => JSX.CSSProperties;
}) {
    let editor: CodeControls | undefined;
    const reading = () => props.body.view() !== View.Preview;
    const finder = createFinder(() => editor, reading);
    const response = () => props.body.response();
    const label = () => (props.full ? 'Response body, full screen' : 'Response body');

    // the body bar's menu: what is done with the body
    const actions = (): MenuItem[] => [
        {
            label: 'Find in body', icon: IconName.Search, shortcut: Key.Find,
            // a drawing has nothing to find: an HTML page gives way to its text, a picture or PDF to its hex
            disabled: !reading() && isDrawn(response()) && !props.body.views().includes(View.Hex),
            run: () => {
                if (!reading()) props.body.setView(isDrawn(response()) ? View.Hex : props.body.views()[0]);
                finder.open();
            },
        },
        {label: props.body.shown().partial ? 'Copy shown body' : 'Copy body', icon: MenuIcon.copy, run: () => void Clipboard.SetText(props.body.shown().text)},
        ...(response().bodyId ? [{label: 'Save body…', icon: IconName.Save, run: () => void saveWholeBody(response())}] : []),
    ];
    const show = (hits: Hits, current: number, query: string) => {
        const hit = hits.hits[current];
        if (hit) finder.reveal(hit.at, hit.at + query.length);
    };

    return (
        <>
            <Bar edge="bottom" soft surface="surface" class={['flex h-8 flex-none items-center justify-between gap-2 px-3', props.entrance]} style={props.delay?.()}>
                <div class="flex min-w-0 items-center gap-2">{props.lead}</div>
                <div class="flex flex-none items-center gap-1">
                    <Show when={props.full && reading() && props.body.shown().language === 'json'}>
                        <Button variant="ghost" size="xs" onClick={() => editor?.collapse()}>Collapse all</Button>
                        <Button variant="ghost" size="xs" onClick={() => editor?.expand()}>Expand all</Button>
                    </Show>
                    <Show when={reading() && props.body.canFilter()}>
                        <Button
                            variant="ghost"
                            size="tool"
                            aria-label="Filter using JSONPath"
                            title="Filter using JSONPath"
                            aria-pressed={props.body.filtering() ? 'true' : 'false'}
                            onClick={() => props.body.openFilter(!props.body.filtering())}
                        >
                            <Icon name={IconName.Filter} size="sm"/>
                        </Button>
                    </Show>
                    <Segmented name={props.full ? 'response-view-full' : 'response-view'} label="Body view" value={props.body.view()} options={props.body.views()} grouped size="sm" onChange={props.body.setView}/>
                    <Show when={!props.full}>
                        <Button variant="ghost" size="tool" aria-label="Full screen" title="Full screen" aria-haspopup="dialog" onClick={() => props.onFullScreen?.()}>
                            <Icon name={IconName.Expand} size="sm"/>
                        </Button>
                    </Show>
                    <Button
                        variant="ghost"
                        size="tool"
                        aria-label="Body actions"
                        title="Body actions"
                        aria-haspopup="menu"
                        onClick={(e) => toggleContextMenu(e.currentTarget, actions())}
                    >
                        <Icon name={IconName.Menu} size="sm"/>
                    </Button>
                </div>
            </Bar>
            {/* ⌘F works with the focus in the body or its find box, not elsewhere in the window */}
            {/* biome-ignore lint/a11y/noStaticElementInteractions: it only hears ⌘F and Escape rising from the editor and the find field inside it, which take the focus themselves */}
            <div class={['relative min-h-30 flex-1', props.entrance]} style={props.delay?.(0.33)} onKeyDown={(e) => finder.onKey(e)}>
                <Show
                    when={reading()}
                    fallback={<BodyDrawing response={response()} html={props.body.html()}/>}
                >
                    <div class="h-full" data-menu={Menu.Response}>
                        <CodeEditor
                            class="h-full"
                            label={label()}
                            readOnly
                            docKey={active().id}
                            value={props.body.shown().text}
                            language={props.body.shown().language}
                            controls={(controls) => { editor = controls; }}
                        />
                    </div>
                </Show>
                <Show when={finder.finding() && reading()}>
                    <BodyFind
                        source={props.body.searchSource()}
                        length={props.body.shown().text.length}
                        note={props.body.searchNote()}
                        focus={finder.pressed()}
                        search={props.body.search}
                        onFound={finder.onFound}
                        show={show}
                        onClose={finder.close}
                    />
                </Show>
                {/* over the foot of the body: the rest being read, or how much is shown */}
                <Show when={!props.body.filtered() && props.body.form()}>
                    {(f) => <BodyPages response={response()} form={f()}/>}
                </Show>
            </div>
            <Show when={props.body.filtering() && props.body.canFilter() && reading()}>
                <BodyFilter filter={props.body.filter} filtered={props.body.filtered()} onClose={() => props.body.openFilter(false)}/>
            </Show>
        </>
    );
}
