import {For} from "solid-js";
import {ShortcutGroup, SHORTCUTS} from "../shell/shortcuts";
import {Bar, Kbd, Text} from "../design-system";

const groups = Object.values(ShortcutGroup).map((title) => ({title, items: SHORTCUTS.filter((s) => s.group === title)}));

export function ShortcutSettings() {
    return (
        <div class="flex flex-col gap-4">
            <For each={groups}>
                {(group) => (
                    <section>
                        <Text as="h3" variant="label" tone="muted" class="pb-1">{group.title}</Text>
                        <dl>
                            <For each={group.items}>
                                {(item) => (
                                    <Bar edge="bottom" class="flex min-h-cell items-center justify-between gap-4">
                                        <dt>{item.what}</dt>
                                        <dd class="flex flex-none gap-1">
                                            <For each={item.keys}>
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
