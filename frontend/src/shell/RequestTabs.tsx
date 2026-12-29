import {createEffect, createSignal, flush, For, onSettled, Show} from "solid-js";
import type {JSX} from "@solidjs/web";
import {Bar, Icon, IconName, onEscape, RowAction, slideFrom, STRIP_TAB_BUTTON, StripButton, type StripMark, stripTab, tabKey} from "../design-system";
import {isRenameKey, Key, tabMoveStep} from "./shortcuts";
import {Menu} from "./menus";
import {closeRunner, runnerTitle} from "../runner/runner";
import {askClose, save} from "../request/saving";
import {active, askRename, holdsWork, nameOf, openNew, show, showRunner, state} from "../request/store";
import {TabLead, TabStatus} from "./TabParts";
import {TabPicker} from "./TabPicker";
import {moveStripTab, stripKey, stripName, type StripTab as OpenTab, stripTabs} from "./tabStrip";

function showTab(tab: OpenTab) {
    if (tab.request) show(tab.request.id);
    else showRunner(tab.runner.id);
}

/** Close a tab, asking first if that would lose something. */
function closeTab(tab: OpenTab) {
    if (tab.request) askClose(tab.request.id);
    else closeRunner(tab.runner.id);
}

const STRIP_ID = 'request-tabs';

// How far a press must move before it is a drag and not a click.
const DRAG_START = 4;
// Dragging this close to the strip's left or right edge scrolls it.
const SCROLL_EDGE = 32;
const SCROLL_STEP = 12;
// Alt and an arrow move the focused tab (tabMoveStep).
const MOVE_KEYS = 'Alt+ArrowLeft Alt+ArrowRight';

/** The tabs' frames in the strip, in order. */
const framesOf = (strip: HTMLElement) => Array.from(strip.querySelectorAll<HTMLElement>('[data-menu]'));

/** Focus the tab shown, once a dialog has closed and given the focus back. */
export const focusShownTab = () => requestAnimationFrame(() => {
    document.getElementById(STRIP_ID)?.querySelector<HTMLElement>('[role="tab"][aria-selected="true"]')?.focus();
});

const requestShown = (id: number) => state.activeId === id && state.runner === undefined;

/** A tab of the strip, for a request or a runner. */
function StripTab(props: {
    /** Its right-click menu, and what the menu acts on. */
    menu: Menu;
    target: number;
    /** Where it is in the strip, for the arrow keys. */
    position: number;
    shown: boolean;
    /** It is being dragged: it follows the pointer, over the others. */
    dragging: boolean;
    /** How far it is drawn from its place while a tab is dragged, in px: a preview of the drop. */
    shift: number;
    /** Its shift slides; off while it follows the pointer, and as a drop settles. */
    glides: boolean;
    /** The line along its top while it is shown: the request's method colour, or the accent. */
    mark: StripMark;
    name: string;
    /** Before the name: the method, or the runner's icon. */
    lead: JSX.Element;
    /** After the name: unsaved work, or a run going on. */
    status: JSX.Element;
    onShow: () => void;
    onClose: () => void;
    /** Move it one place left (-1) or right (1). */
    onMove: (step: number) => void;
    /** A request's: F2 or a double click renames it. */
    onRename?: () => void;
}) {
    // A tab is as wide as what it holds, up to 196px (a New Request tab and 40% more); past that
    // the name gives way (min-w-0 lets it shrink) and fades out on its right.
    let name!: HTMLSpanElement;
    const [clipped, setClipped] = createSignal(false);
    // CSS cannot tell whether text overflows, so the name is checked when it changes and when its
    // box resizes (the observer also reports once as it starts). A short name is never faded.
    createEffect(
        () => props.name,
        () => {
            const observer = new ResizeObserver(() => setClipped(name.scrollWidth > name.clientWidth));
            observer.observe(name);
            return () => observer.disconnect();
        },
    );
    return (
        <div
            data-menu={props.menu}
            data-target={props.target}
            class={[stripTab(props.mark, props.shown, props.dragging), {'motion-safe:transition-transform': props.glides}]}
            style={{transform: props.shift ? `translateX(${props.shift}px)` : undefined}}
        >
            <button
                type="button"
                role="tab"
                class={STRIP_TAB_BUTTON}
                aria-selected={props.shown ? 'true' : 'false'}
                tabindex={props.shown ? 0 : -1}
                aria-keyshortcuts={props.onRename ? `${Key.Rename} ${MOVE_KEYS}` : MOVE_KEYS}
                onClick={() => props.onShow()}
                onDblClick={() => props.onRename?.()}
                onKeyDown={(e) => {
                    if (props.onRename && isRenameKey(e)) {
                        e.preventDefault();
                        props.onRename();
                        return;
                    }
                    const step = tabMoveStep(e);
                    if (step !== undefined) {
                        e.preventDefault();
                        props.onMove(step);
                        return;
                    }
                    const next = tabKey(e, props.position, stripTabs().length);
                    if (next !== undefined) showTab(stripTabs()[next]);
                }}
            >
                {props.lead}
                <span ref={name} class={['min-w-0 overflow-hidden', {'mask-r-from-[calc(100%-12px)]': clipped()}]}>{props.name}</span>
                {props.status}
            </button>
            {/* always there on the shown tab, and on the others under the pointer or the focus */}
            <RowAction
                icon={IconName.Close}
                label={`Close ${props.name}`}
                title={props.shown ? `Close (${Key.Close})` : 'Close'}
                reveal={props.shown ? 'always' : 'hover'}
                class="absolute top-1/2 right-1 -translate-y-1/2"
                onClick={() => props.onClose()}
            />
        </div>
    );
}

export function RequestTabs() {
    let strip!: HTMLDivElement;
    // where a press on a tab started, until it becomes a drag or ends
    let press: {from: number; x: number; scroll: number; pointer: number} | undefined;
    // a drag has just ended: the click that follows it must not show the tab
    let dragged = false;
    /** The tab being dragged, the gap it would land in (0 is before the first), and how far it has been dragged. */
    const [drag, setDrag] = createSignal<{from: number; slot: number; dx: number}>();
    // a drop is settling: the tabs take their new places without sliding there again
    const [settling, setSettling] = createSignal(false);
    const [said, setSaid] = createSignal('');
    // there are more tabs than fit, so a list of them is offered
    const [overflows, setOverflows] = createSignal(false);

    // The gap is the one the dragged tab's middle is in, among the middles of the tabs where
    // they sit in the layout (offsetLeft ignores the preview's shift, which would otherwise move
    // the gap as the tabs slide).
    const slotAt = (from: number, dx: number) => {
        const tabs = framesOf(strip);
        const middle = tabs[from].offsetLeft + tabs[from].offsetWidth / 2 + dx;
        return tabs.filter((tab) => tab.offsetLeft + tab.offsetWidth / 2 < middle).length;
    };
    // the gaps either side of the tab change nothing
    const moves = (d: {from: number; slot: number}) => d.slot !== d.from && d.slot !== d.from + 1;
    /**
     * The drop, previewed: the dragged tab follows the pointer, and the tabs it has passed slide
     * over by its width into the place it leaves. Every other tab stays put.
     */
    const shiftAt = (index: number) => {
        const d = drag();
        if (d?.from === index) return d.dx;
        if (!d || !moves(d)) return 0;
        const width = framesOf(strip)[d.from].offsetWidth;
        const to = d.slot > d.from ? d.slot - 1 : d.slot;
        if (to > d.from && index > d.from && index <= to) return -width;
        if (to < d.from && index >= to && index < d.from) return width;
        return 0;
    };

    const move = (from: number, to: number) => {
        const tab = stripTabs()[from];
        const count = stripTabs().length;
        if (!tab || to < 0 || to >= count) return;
        moveStripTab(from, to);
        setSaid(`${stripName(tab)}, moved to ${to + 1} of ${count}`);
    };
    /** Alt and an arrow on the focused tab, which is the shown one: it keeps the focus as it moves. */
    const moveByKey = (from: number, step: number) => {
        move(from, from + step);
        // a moved element loses the focus
        focusShownTab();
    };

    const end = (drop: boolean) => {
        const d = drag();
        if (press && strip.hasPointerCapture(press.pointer)) strip.releasePointerCapture(press.pointer);
        press = undefined;
        if (d) dragged = true;
        // not dropped, or dropped where it was: everything slides back
        if (!d || !drop || !moves(d)) {
            setDrag(undefined);
            return;
        }
        // The tabs it passed are drawn in their new places already, so they move there in the
        // layout with no slide. The dropped tab is drawn under the pointer: it slides from there.
        const tab = framesOf(strip)[d.from];
        const drawn = tab.getBoundingClientRect().left;
        setSettling(true);
        setDrag(undefined);
        move(d.from, d.slot > d.from ? d.slot - 1 : d.slot);
        // the new order on screen now, to measure where the tab has landed
        flush();
        slideFrom(tab, drawn - tab.getBoundingClientRect().left);
        requestAnimationFrame(() => setSettling(false));
    };

    // Escape cancels the drag
    createEffect(() => !!drag(), (dragging) => (dragging ? onEscape(() => end(false)) : undefined));

    onSettled(() => {
        // Caught before the tab's own click, which would show the tab dropped.
        const afterDrag = (e: MouseEvent) => {
            if (!dragged) return;
            dragged = false;
            e.stopPropagation();
        };
        strip.addEventListener('click', afterDrag, true);
        return () => strip.removeEventListener('click', afterDrag, true);
    });

    // Looked at again as tabs come and go, and as the strip or a tab changes its width.
    createEffect(
        () => stripTabs(),
        () => {
            const observer = new ResizeObserver(() => setOverflows(strip.scrollWidth > strip.clientWidth));
            observer.observe(strip);
            for (const tab of framesOf(strip)) observer.observe(tab);
            return () => observer.disconnect();
        },
    );

    // Keeps the selected tab in view when there are more tabs than fit. The tabs are watched
    // too, as closing or moving one moves it.
    createEffect(
        () => [state.activeId, state.runner, stripTabs()],
        () => {
            const tab = strip.querySelector('[role="tab"][aria-selected="true"]')?.parentElement;
            if (!tab) return;
            // Reports once as it starts, and again when the strip narrows (the window or the
            // sidebar is resized) or the tab widens (a longer name, the unsaved dot).
            const observer = new ResizeObserver(() => tab.scrollIntoView({block: 'nearest', inline: 'nearest'}));
            observer.observe(strip);
            observer.observe(tab);
            return () => observer.disconnect();
        },
    );

    return (
        <Bar edge="bottom" surface="surface" class="flex h-bar flex-none">
            <div
                ref={strip}
                id={STRIP_ID}
                // relative, so the tabs' offsetLeft is measured from the strip
                class={['relative flex min-w-0 touch-none overflow-x-auto scrollbar-none', {'cursor-grabbing': !!drag()}]}
                role="tablist"
                aria-label="Open requests"
                onPointerDown={(e) => {
                    // the click after a drag may never come (the pointer left the strip), so it is
                    // forgotten here rather than swallowing this press's click
                    dragged = false;
                    // a tab is dragged by its body, not by its close button
                    const target = e.target as Element;
                    const tab = target.closest<HTMLElement>('[data-menu]');
                    if (e.button !== 0 || !tab || !target.closest('[role="tab"]')) return;
                    press = {from: framesOf(strip).indexOf(tab), x: e.clientX, scroll: strip.scrollLeft, pointer: e.pointerId};
                }}
                onPointerMove={(e) => {
                    if (!press) return;
                    if (!drag()) {
                        if (Math.abs(e.clientX - press.x) < DRAG_START) return;
                        // the strip, not the tab, as a moved tab would lose it
                        strip.setPointerCapture(press.pointer);
                    }
                    // near an edge of the strip, bring more tabs into view
                    const edge = strip.getBoundingClientRect();
                    if (e.clientX < edge.left + SCROLL_EDGE) strip.scrollLeft -= SCROLL_STEP;
                    else if (e.clientX > edge.right - SCROLL_EDGE) strip.scrollLeft += SCROLL_STEP;
                    // how far it has moved in the strip, which may have scrolled under it
                    const dx = e.clientX - press.x + strip.scrollLeft - press.scroll;
                    setDrag({from: press.from, slot: slotAt(press.from, dx), dx});
                }}
                // With no scrollbar to drag, a mouse wheel turned up or down scrolls the tabs sideways.
                onWheel={(e) => {
                    if (e.deltaX || !e.deltaY || strip.scrollWidth <= strip.clientWidth) return;
                    e.preventDefault();
                    strip.scrollLeft += e.deltaY;
                }}
                onPointerUp={() => end(true)}
                onPointerCancel={() => end(false)}
            >
                <For each={stripTabs()} keyed={stripKey}>
                    {(tab, index) => (
                        <Show
                            when={tab().request}
                            fallback={
                                <Show when={tab().runner}>
                                    {(runner) => (
                                        <StripTab
                                            menu={Menu.Runner}
                                            target={runner().id}
                                            position={index()}
                                            shown={state.runner === runner().id}
                                            dragging={drag()?.from === index()}
                                            glides={!settling() && drag()?.from !== index()}
                                            shift={shiftAt(index())}
                                            mark="runner"
                                            name={runnerTitle(runner())}
                                            lead={<TabLead tab={tab()}/>}
                                            status={<TabStatus tab={tab()}/>}
                                            onShow={() => showRunner(runner().id)}
                                            onClose={() => closeTab(tab())}
                                            onMove={(step) => moveByKey(index(), step)}
                                        />
                                    )}
                                </Show>
                            }
                        >
                            {(request) => (
                                <StripTab
                                    menu={Menu.Tab}
                                    target={request().id}
                                    position={index()}
                                    shown={requestShown(request().id)}
                                    dragging={drag()?.from === index()}
                                    glides={!settling() && drag()?.from !== index()}
                                    shift={shiftAt(index())}
                                    mark={request().method}
                                    name={nameOf(request())}
                                    lead={<TabLead tab={tab()}/>}
                                    status={<TabStatus tab={tab()}/>}
                                    onShow={() => show(request().id)}
                                    onClose={() => closeTab(tab())}
                                    onMove={(step) => moveByKey(index(), step)}
                                    onRename={() => askRename(request().id)}
                                />
                            )}
                        </Show>
                    )}
                </For>
            </div>
            <p class="sr-only" aria-live="polite">{said()}</p>
            {/* as wide as the bar is tall (h-bar) */}
            <StripButton edge="both" class="w-bar" aria-label="New tab" title={`New tab (${Key.NewTab})`} onClick={() => openNew()}>
                <Icon name={IconName.Plus}/>
            </StripButton>
            <Show when={overflows()}>
                <TabPicker
                    isShown={(tab) => (tab.request ? requestShown(tab.request.id) : state.runner === tab.runner.id)}
                    onPick={(tab) => {
                        showTab(tab);
                        flush(); // showing a tab may change the strip, which is read below
                        // the one shown already may have been scrolled out of view, and showing it again does nothing
                        framesOf(strip)[stripTabs().findIndex((other) => stripKey(other) === stripKey(tab))]?.scrollIntoView({block: 'nearest', inline: 'nearest'});
                        focusShownTab();
                    }}
                    onClose={closeTab}
                    onGone={focusShownTab}
                />
            </Show>
            {/*
              Saves the selected tab. The full height of the bar, like the tabs. Muted while there is
              nothing to lose, but not disabled, so that it keeps the focus after saving.
            */}
            <StripButton
                edge="left"
                ready={holdsWork(active()) && state.runner === undefined}
                class="ml-auto px-4"
                title={`Save (${Key.Save})`}
                // a runner tab has nothing to save
                onClick={() => { if (state.runner === undefined) void save(); }}
            >
                <Icon name={IconName.Save} size="sm"/>
                Save
            </StripButton>
        </Bar>
    );
}
