import {For} from "solid-js";
import {ShortcutGroup, SHORTCUTS} from "../shell/shortcuts";

const groups = Object.values(ShortcutGroup).map((title) => ({title, items: SHORTCUTS.filter((s) => s.group === title)}));

export function ShortcutSettings() {
    return (
        <div class="flex flex-col gap-4">
            <For each={groups}>
                {(group) => (
                    <section>
                        <h3 class="pb-1 type-label text-muted">{group.title}</h3>
                        <dl>
                            <For each={group.items}>
                                {(item) => (
                                    <div class="flex min-h-[30px] items-center justify-between gap-4 border-b border-border">
                                        <dt>{item.what}</dt>
                                        <dd class="flex flex-none gap-1">
                                            <For each={item.keys}>
                                                {(key) => <kbd class="rounded-sm border border-border-strong px-[5px] type-code-sm leading-4 text-muted">{key}</kbd>}
                                            </For>
                                        </dd>
                                    </div>
                                )}
                            </For>
                        </dl>
                    </section>
                )}
            </For>
        </div>
    );
}
