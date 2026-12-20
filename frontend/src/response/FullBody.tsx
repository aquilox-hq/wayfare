import {Clipboard} from "@wailsio/runtime";
import {createSignal, Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Bar, Button, type CodeControls, CodeEditor, Icon, IconName, Modal, Segmented, Text} from "../design-system";
import {formatSize} from "../lib/format";
import type {Hits} from "../lib/find";
import {active} from "../request/store";
import {Key} from "../shell/shortcuts";
import {BodyDrawing} from "./BodyDrawing";
import {BodyFilter, BodyFind, type Finder} from "./BodyFind";
import {mediaType, type Shown, View} from "./bodyView";

const COPIED_FOR = 1500; // ms the tick stays

/** Copies the body as it is shown, in the full-screen view's bar; the tick says it is done. */
function CopyBody(props: {text: string; partial: boolean}) {
    const [copied, setCopied] = createSignal(false);
    let timer: number | undefined;
    const label = () => (copied() ? 'Copied' : props.partial ? 'Copy shown body' : 'Copy body');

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

/**
 * The body over the whole window, with room to look through it. It shows what
 * the pane shows, and has its own find box; the filter is the pane's.
 */
export function FullBody(props: {
    response: HttpResponse;
    shown: Shown;
    /** The text as the editor draws it, its longest lines broken (lib/lines). */
    drawn: string;
    /** An HTML page as read so far, for its Preview. */
    html: string;
    view: View;
    views: View[];
    onView: (view: View) => void;
    open: boolean;
    onClose: () => void;
    /** The find box's: what is searched, the search, and going to a hit. */
    finder: Finder;
    source: string;
    note: string;
    search: (query: string) => Hits;
    show: (hits: Hits, current: number, query: string) => void;
    /** For JSON: the filter bar, shared with the pane, and its result. */
    canFilter: boolean;
    filtering: boolean;
    onFiltering: (open: boolean) => void;
    filter: (path: string) => Promise<void>;
    filtered: boolean;
    onEditor: (editor: CodeControls) => void;
}) {
    let editor: CodeControls | undefined;
    const reading = () => props.view !== View.Preview;

    return (
        <Modal title="Response body" size="full" open={props.open} onClose={props.onClose}>
            {/* built only while open, so a large body is not drawn twice */}
            <Show when={props.open}>
                <Bar edge="bottom" class="flex h-bar flex-none items-center justify-between gap-2 px-4">
                    <Text as="p" variant="code-sm" tone="muted" select class="min-w-0 truncate">
                        {mediaType(props.response)} · {formatSize(props.response.size)}
                        <Show when={props.shown.partial}><Text tone="warning"> · only the start is shown</Text></Show>
                    </Text>
                    <div class="flex flex-none items-center gap-1">
                        <Show when={props.shown.language === 'json' && reading()}>
                            <Button variant="ghost" size="sm" onClick={() => editor?.collapse()}>Collapse all</Button>
                            <Button variant="ghost" size="sm" onClick={() => editor?.expand()}>Expand all</Button>
                        </Show>
                        <Show when={reading()}>
                            <Button variant="ghost" size="icon" aria-label="Find in body" title={`Find in body (${Key.Find})`} aria-pressed={props.finder.finding() ? 'true' : 'false'} onClick={() => (props.finder.finding() ? props.finder.close() : props.finder.open())}>
                                <Icon name={IconName.Search} size="sm"/>
                            </Button>
                            <Show when={props.canFilter}>
                                <Button variant="ghost" size="icon" aria-label="Filter using JSONPath" title="Filter using JSONPath" aria-pressed={props.filtering ? 'true' : 'false'} onClick={() => props.onFiltering(!props.filtering)}>
                                    <Icon name={IconName.Filter} size="sm"/>
                                </Button>
                            </Show>
                        </Show>
                        <Segmented name="response-view-full" label="Body view" value={props.view} options={props.views} grouped onChange={props.onView}/>
                        <CopyBody text={props.shown.text} partial={props.shown.partial}/>
                    </div>
                </Bar>
                <Bar edge="none" surface="well" class="relative min-h-0 flex-1">
                    {/* biome-ignore lint/a11y/noStaticElementInteractions: it only hears ⌘F and Escape rising from the editor and the find box inside it, which take the focus themselves */}
                    <div class="h-full" onKeyDown={(e) => props.finder.onKey(e)}>
                        <Show
                            when={reading()}
                            fallback={<BodyDrawing response={props.response} html={props.html}/>}
                        >
                            <CodeEditor
                                class="h-full"
                                label="Response body, full screen"
                                readOnly
                                docKey={active().id}
                                value={props.drawn}
                                language={props.shown.language}
                                controls={(controls) => { editor = controls; props.onEditor(controls); }}
                            />
                        </Show>
                        <Show when={props.finder.finding() && reading()}>
                            <BodyFind
                                source={props.source}
                                length={props.shown.text.length}
                                note={props.note}
                                focus={props.finder.pressed()}
                                search={props.search}
                                onFound={props.finder.onFound}
                                show={props.show}
                                onClose={props.finder.close}
                            />
                        </Show>
                    </div>
                </Bar>
                <Show when={props.filtering && props.canFilter && reading()}>
                    <BodyFilter filter={props.filter} filtered={props.filtered} onClose={() => props.onFiltering(false)}/>
                </Show>
            </Show>
        </Modal>
    );
}
