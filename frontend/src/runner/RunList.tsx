import {createSignal, For, onSettled, Show} from "solid-js";
import {Checkbox, Icon, IconName, MethodTag, Pill} from "../design-system";
import {plural} from "../lib/format";
import {checkRow, moveRow, type RunCheck, type Runner} from "./runner";

// How far a press must move before it is a drag and not a click.
const DRAG_START = 4;
// The variable pills a row shows before it sums up the rest.
const MAX_PILLS = 3;
// Dragging this close to the list's top or bottom edge scrolls it.
const SCROLL_EDGE = 32;
const SCROLL_STEP = 12;

/**
 * What a request hands on to later ones, and what it takes from earlier ones:
 * only the variables some request of the run sets.
 */
function VariablePills(props: {path: string; check?: RunCheck}) {
    const uses = () => props.check?.uses.get(props.path);
    const handed = () => new Set([...(props.check?.uses.values() ?? [])].flatMap((u) => u.sets ?? []));
    const reads = () => (uses()?.reads ?? []).filter((name) => handed().has(name) && !uses()?.sets?.includes(name));
    const all = () => [...(uses()?.sets ?? []).map((name) => ({name, sets: true})), ...reads().map((name) => ({name, sets: false}))];
    // a few, so a row stays one line; the rest in one pill that names them
    const shown = () => all().slice(0, MAX_PILLS);
    const rest = () => all().slice(MAX_PILLS);
    const said = (v: {name: string; sets: boolean}) => `${v.sets ? 'sets' : 'reads'} ${v.name}`;
    return (
        <span class="flex max-w-[45%] flex-none flex-wrap justify-end gap-1">
            <For each={shown()}>
                {(v) => (
                    <Pill variant={v.sets ? 'muted' : 'outline'} mono title={v.sets ? 'A script of this request sets it' : 'An earlier request sets it'}>
                        <span class="text-faint">{v.sets ? 'sets' : 'reads'}</span>
                        <span class={v.sets ? 'text-foreground' : 'text-muted'}>{v.name}</span>
                    </Pill>
                )}
            </For>
            <Show when={rest().length}>
                <Pill variant="outline" mono title={rest().map(said).join(', ')}>+{rest().length}</Pill>
            </Show>
        </span>
    );
}

/**
 * The list of requests, to tick and to put in order: by dragging a row, or with
 * Alt and the arrow keys on its checkbox.
 */
export function RunList(props: {runner: Runner; check?: RunCheck}) {
    let list!: HTMLOListElement;
    // where a press started, until it becomes a drag or ends
    let press: {index: number; y: number; pointer: number; row: HTMLElement} | undefined;
    // a drag has just ended: the click that follows it must not tick the row
    let dragged = false;
    /** The row being dragged, and the gap it would land in: 0 is above the first row. */
    const [drag, setDrag] = createSignal<{from: number; slot: number}>();
    const [said, setSaid] = createSignal('');

    const rows = () => Array.from(list.children) as HTMLElement[];
    const slotAt = (y: number) => rows().filter((row) => row.getBoundingClientRect().top + row.offsetHeight / 2 < y).length;
    // the slots either side of the row change nothing
    const moves = (d: {from: number; slot: number}) => d.slot !== d.from && d.slot !== d.from + 1;
    const lineAt = (slot: number) => {
        const all = rows();
        const row = all[Math.min(slot, all.length - 1)];
        return slot < all.length ? row.offsetTop : row.offsetTop + row.offsetHeight;
    };

    const end = (drop: boolean) => {
        const d = drag();
        if (press?.row.hasPointerCapture(press.pointer)) press.row.releasePointerCapture(press.pointer);
        press = undefined;
        setDrag(undefined);
        if (!d) return;
        dragged = true;
        if (drop && moves(d)) move(d.from, d.slot > d.from ? d.slot - 1 : d.slot, false);
    };

    const move = (from: number, to: number, keepFocus: boolean) => {
        const row = props.runner.rows[from];
        moveRow(props.runner.id, from, to);
        setSaid(`${row.name}, moved to ${to + 1} of ${props.runner.rows.length}`);
        // a moved element loses the focus
        if (keepFocus) requestAnimationFrame(() => rows()[to]?.querySelector('input')?.focus());
    };

    onSettled(() => {
        const cancel = (e: KeyboardEvent) => {
            if (e.key !== 'Escape' || !drag()) return;
            e.preventDefault();
            e.stopPropagation();
            end(false);
        };
        document.addEventListener('keydown', cancel, true);
        return () => document.removeEventListener('keydown', cancel, true);
    });

    return (
        <div class="relative">
            <ol ref={list} class={['flex flex-col', {'cursor-grabbing': !!drag()}]} aria-label="Requests to run">
                <For each={props.runner.rows} keyed={(row) => row.path}>
                    {(row, index) => (
                        // biome-ignore lint/a11y/useKeyWithClickEvents: a click on the row ticks its checkbox, which takes the keys
                        <li
                            class={[
                                'flex min-h-[44px] touch-none items-center gap-3 border-b border-border px-4 py-1.5 last:border-b-0 hover:bg-selected/40',
                                drag() ? {'opacity-45': drag()!.from === index()} : 'cursor-grab',
                            ]}
                            onPointerDown={(e) => {
                                // the checkbox is clicked, not dragged
                                if (e.button !== 0 || (e.target as Element).closest('input')) return;
                                press = {index: index(), y: e.clientY, pointer: e.pointerId, row: e.currentTarget};
                            }}
                            onPointerMove={(e) => {
                                if (!press) return;
                                if (!drag()) {
                                    if (Math.abs(e.clientY - press.y) < DRAG_START) return;
                                    press.row.setPointerCapture(press.pointer);
                                }
                                // near an edge of the scrolling list, bring more rows into view
                                const box = list.closest<HTMLElement>('[data-scrolls]');
                                if (box) {
                                    const edge = box.getBoundingClientRect();
                                    if (e.clientY < edge.top + SCROLL_EDGE) box.scrollTop -= SCROLL_STEP;
                                    else if (e.clientY > edge.bottom - SCROLL_EDGE) box.scrollTop += SCROLL_STEP;
                                }
                                setDrag({from: press.index, slot: slotAt(e.clientY)});
                            }}
                            onPointerUp={() => end(true)}
                            onPointerCancel={() => end(false)}
                            onClick={(e) => {
                                if (dragged) {
                                    dragged = false;
                                    return;
                                }
                                // the whole row ticks its box
                                if (!(e.target as Element).closest('input')) checkRow(props.runner.id, index(), !row().on);
                            }}
                        >
                            <Icon name={IconName.Grip} size="sm" class="text-faint"/>
                            <span class="w-5 flex-none type-code-sm text-faint">{index() + 1}</span>
                            <Checkbox
                                checked={row().on}
                                aria-label={`Run ${row().name}`}
                                aria-keyshortcuts="Alt+ArrowUp Alt+ArrowDown"
                                onChange={(e) => checkRow(props.runner.id, index(), e.currentTarget.checked)}
                                onKeyDown={(e) => {
                                    if (!e.altKey || (e.key !== 'ArrowUp' && e.key !== 'ArrowDown')) return;
                                    e.preventDefault();
                                    const to = index() + (e.key === 'ArrowUp' ? -1 : 1);
                                    if (to >= 0 && to < props.runner.rows.length) move(index(), to, true);
                                }}
                            />
                            <MethodTag method={row().method} width="md"/>
                            <span class="flex min-w-0 flex-1 flex-col">
                                <span class={['truncate type-body-strong', {'text-muted': !row().on}]}>{row().name}</span>
                                <span class="truncate type-code-sm text-faint">{row().url}</span>
                            </span>
                            <Show when={row().on}>
                                <VariablePills path={row().path} check={props.check}/>
                            </Show>
                            <span class="w-14 flex-none text-right type-small text-faint">{plural(row().tests, 'test')}</span>
                        </li>
                    )}
                </For>
            </ol>
            <Show when={drag() && moves(drag()!)}>
                <div class="pointer-events-none absolute right-2 left-2 h-0.5 -translate-y-px rounded-full bg-accent" style={{top: `${lineAt(drag()!.slot)}px`}} aria-hidden="true"/>
            </Show>
            <p class="sr-only" aria-live="polite">{said()}</p>
        </div>
    );
}
