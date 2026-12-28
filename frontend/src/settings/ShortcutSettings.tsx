import {createMemo, createSignal, For, Show} from "solid-js";
import {ShortcutGroup, SHORTCUTS} from "../shell/shortcuts";
import {Bar, EmptyState, Icon, IconName, Kbd, SearchField, Text} from "../design-system";
import {search} from "../lib/search";

const groupIcons: Record<ShortcutGroup, IconName> = {
    [ShortcutGroup.General]: IconName.Sliders,
    [ShortcutGroup.Tabs]: IconName.PanelTop,
    [ShortcutGroup.Runner]: IconName.Play,
    [ShortcutGroup.Sidebar]: IconName.PanelLeft,
};

// What people type for a key that is shown by its sign or a short name.
const keyWords: Record<string, string> = {
    '⌘': 'cmd command',
    '⌥': 'alt option',
    '⇧': 'shift',
    '⌫': 'delete backspace',
    '←': 'left arrow',
    '→': 'right arrow',
    '↑': 'up arrow',
    '↓': 'down arrow',
    Ctrl: 'control',
    Esc: 'escape',
    Enter: 'return',
};

/** The words that find a shortcut besides what it does: its group and its keys. */
function alsoFoundBy(group: ShortcutGroup, keys: string[]) {
    const names = keys.flatMap((key) => key.split(' ')); // "⌘ S" is one key cap, but two keys
    return [group, ...keys, ...names.map((name) => keyWords[name] ?? '')].join(' ');
}

const groups = Object.values(ShortcutGroup).map((title) => ({
    title,
    icon: groupIcons[title],
    items: SHORTCUTS.filter((s) => s.group === title).map((s) => ({label: s.what, also: alsoFoundBy(title, s.keys), keys: s.keys})),
}));

export function ShortcutSettings() {
    const [query, setQuery] = createSignal('');
    // the groups stay in their places, so that the list does not jump about while typing
    const found = createMemo(() => groups.map((group) => ({...group, items: search(group.items, query())})).filter((group) => group.items.length));

    return (
        <div class="flex flex-col gap-4">
            <SearchField label="Search shortcuts" value={query()} onInput={setQuery}/>
            <Show when={!found().length}><EmptyState>No shortcut matches “{query().trim()}”.</EmptyState></Show>
            <For each={found()} keyed={(group) => group.title}>
                {(group) => (
                    <section>
                        <Text as="h3" variant="label" tone="muted" class="flex items-center gap-2 pb-1">
                            <Icon name={group().icon} size="sm" quiet/>{group().title}
                        </Text>
                        <dl>
                            <For each={group().items} keyed={(item) => item.label}>
                                {(item) => (
                                    <Bar edge="bottom" class="flex min-h-cell items-center justify-between gap-4">
                                        <dt>{item().label}</dt>
                                        <dd class="flex flex-none gap-1">
                                            <For each={item().keys}>
                                                {(key) => <Kbd>{key}</Kbd>}
                                            </For>
                                        </dd>
                                    </Bar>
                                )}
                            </For>
                        </dl>
                    </section>
                )}
            </For>
        </div>
    );
}
