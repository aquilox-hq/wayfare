import {createEffect, createMemo, createSignal, For, Show} from "solid-js";
import {Bar, Button, EmptyState, Icon, IconName, Input, Segmented, Text} from "../design-system";
import {ConsoleFilter, isError, keeps, rowsOf} from "../lib/console";
import {plural} from "../lib/format";
import {Key} from "../shell/shortcuts";
import {clearConsole, closeConsole, consoleEntries} from "./console";
import {ConsoleRowView} from "./ConsoleRows";

// how near the end, in pixels, still counts as at the end
const AT_END = 8;

/** The console: every send and what its scripts wrote, newest at the foot, narrowed by a filter. */
export function ConsolePanel() {
    const [text, setText] = createSignal('');
    const [filter, setFilter] = createSignal(ConsoleFilter.All);
    // the sends opened to show what went each way, by number
    const [opened, setOpened] = createSignal<ReadonlySet<number>>(new Set());
    const allRows = createMemo(() => consoleEntries().flatMap(rowsOf));
    const rows = createMemo(() => allRows().filter((row) => keeps(row, filter(), text())));
    // what the Errors filter would show, so the number and that list agree
    const errors = createMemo(() => allRows().filter(isError).length);

    const toggle = (id: number) => setOpened((now) => {
        const next = new Set(now);
        if (!next.delete(id)) next.add(id);
        return next;
    });
    const clear = () => {
        clearConsole();
        setOpened(new Set<number>());
    };

    // Like a log, it follows what comes in while its end is in view, and stays
    // where it is while something further up is being read.
    let scroller!: HTMLDivElement;
    let following = true;
    // Kept while closed, it is still laid out, so this holds then too.
    createEffect(
        () => rows().length,
        () => { if (following) scroller.scrollTop = scroller.scrollHeight; },
    );

    return (
        <section aria-label="Console" class="flex h-full min-h-0 flex-col">
            <Bar as="header" edge="bottom" soft surface="surface" class="flex h-bar flex-none items-center gap-3 px-3">
                {/* the icon of the status bar's Console button, which opens the panel */}
                <span class="flex flex-none items-center gap-2">
                    <Icon name={IconName.Terminal} size="sm" tone="muted"/>
                    <Text as="h2" variant="label" tone="muted">Console</Text>
                </span>
                {/* the field fills this, which gives up width first, as the work area beside a wide sidebar can be 600px */}
                <span class="w-56 min-w-24 shrink">
                    <Input
                        search
                        placeholder="Filter"
                        aria-label="Filter the console"
                        value={text()}
                        onInput={(e) => setText(e.currentTarget.value)}
                    />
                </span>
                <Segmented
                    name="console-filter"
                    label="Show"
                    grouped
                    size="sm"
                    value={filter()}
                    options={Object.values(ConsoleFilter)}
                    onChange={setFilter}
                />
                <span class="ml-auto flex items-center gap-1 whitespace-nowrap">
                    <Text variant="small" tone="faint">{plural(consoleEntries().length, 'request')}</Text>
                    <Show when={errors()}>
                        <Text variant="small" tone="faint">·</Text>
                        <Text variant="small" tone="danger">{plural(errors(), 'error')}</Text>
                    </Show>
                </span>
                <span class="flex items-center gap-1">
                    <Button variant="ghost" size="xs" disabled={!consoleEntries().length} onClick={clear}>Clear</Button>
                    <Button variant="ghost" size="icon" aria-label="Close the console" title={`Close the console (${Key.Console})`} onClick={closeConsole}>
                        <Icon name={IconName.Close}/>
                    </Button>
                </span>
            </Bar>
            <div
                ref={scroller}
                class="min-h-0 flex-1 overflow-auto py-0.5"
                onScroll={() => { following = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < AT_END; }}
            >
                <Show
                    when={consoleEntries().length}
                    fallback={<EmptyState class="px-3 py-2">Requests you send, and what their scripts write to the console, appear here.</EmptyState>}
                >
                    <Show when={rows().length} fallback={<EmptyState class="px-3 py-2">Nothing matches the filter.</EmptyState>}>
                        <ul class="flex flex-col">
                            <For each={rows()} keyed={(row) => row.key}>
                                {(row) => <ConsoleRowView row={row()} open={opened().has(row().entry.id)} onToggle={() => toggle(row().entry.id)}/>}
                            </For>
                        </ul>
                    </Show>
                </Show>
            </div>
        </section>
    );
}
