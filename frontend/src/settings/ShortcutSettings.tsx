import {For} from "solid-js";
import {ShortcutGroup, SHORTCUTS} from "../shell/shortcuts";
import {Bar, Icon, IconName, Kbd, Text} from "../design-system";

const groupIcons: Record<ShortcutGroup, IconName> = {
    [ShortcutGroup.General]: IconName.Sliders,
    [ShortcutGroup.Tabs]: IconName.PanelTop,
    [ShortcutGroup.Runner]: IconName.Play,
    [ShortcutGroup.Sidebar]: IconName.PanelLeft,
};

const groups = Object.values(ShortcutGroup).map((title) => ({title, icon: groupIcons[title], items: SHORTCUTS.filter((s) => s.group === title)}));

export function ShortcutSettings() {
    return (
        <div class="flex flex-col gap-4">
            <For each={groups}>
                {(group) => (
                    <section>
                        <Text as="h3" variant="label" tone="muted" class="flex items-center gap-2 pb-1">
                            <Icon name={group.icon} size="sm" quiet/>{group.title}
                        </Text>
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
