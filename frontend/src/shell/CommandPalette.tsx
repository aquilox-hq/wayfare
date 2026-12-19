import {createMemo, createSignal, flush, For, onSettled, Show} from "solid-js";
import {findCommands, type Command, type CommandGroup} from "./commands";
import {EmptyState, MethodTag, shownModal} from "../design-system";
import {Key} from "./shortcuts";

const LIST = 'command-list';
const optionId = (index: number) => `${LIST}-${index}`;

/**
 * The top bar's search field. What is typed filters the sidebar, as it also
 * narrows the list of commands under the field. The focus stays in the field:
 * the arrows move through the list, Enter runs, and Escape closes. Starting with
 * "/" picks a group to look in; Tab or Enter completes its name.
 */
export function CommandPalette(props: {query: string; onQuery: (query: string) => void}) {
    let input!: HTMLInputElement;
    const [open, setOpen] = createSignal(false);
    const [picked, setPicked] = createSignal(0);
    const found = createMemo(() => (open() ? findCommands(props.query) : []));
    // the list can shrink under the highlight
    const current = () => Math.min(picked(), found().length - 1);
    const groups = createMemo(() => {
        const list: {name: CommandGroup; items: {command: Command; index: number}[]}[] = [];
        found().forEach((command, index) => {
            if (list.at(-1)?.name !== command.group) list.push({name: command.group, items: []});
            list.at(-1)!.items.push({command, index});
        });
        return list;
    });

    const show = () => {
        if (open()) return;
        setPicked(0);
        setOpen(true);
    };

    const run = (command: Command) => {
        if (command.complete !== undefined) {
            props.onQuery(command.complete);
            setPicked(0);
            return;
        }
        setOpen(false);
        props.onQuery(''); // or the sidebar would stay filtered
        // first, so that a dialog the command opens does not hand the focus back here
        input.blur();
        command.run();
    };

    const move = (step: number) => {
        const length = found().length;
        if (!length) return;
        setPicked((current() + step + length) % length);
        flush(); // the highlight is read back below
        document.getElementById(optionId(current()))?.scrollIntoView({block: 'nearest'});
    };

    onSettled(() => {
        const summon = (e: KeyboardEvent) => {
            if (!(e.metaKey || e.ctrlKey) || e.key.toLowerCase() !== 'k') return;
            e.preventDefault();
            if (shownModal()) return;
            input.focus();
            input.select();
            show();
        };
        document.addEventListener('keydown', summon);
        return () => document.removeEventListener('keydown', summon);
    });

    return (
        <div class="relative ml-auto flex-[0_1_246px] [--wails-draggable:no-drag]">
            <input
                ref={input}
                type="search"
                role="combobox"
                class="focus-field block h-[26px] w-full rounded-md border border-border bg-ground pr-14 pl-3 type-small text-muted placeholder:text-muted"
                placeholder="Search or run a command"
                aria-label="Search or run a command"
                aria-expanded={open() ? 'true' : 'false'}
                aria-controls={LIST}
                aria-activedescendant={open() && found().length ? optionId(current()) : undefined}
                autocomplete="off"
                spellcheck="false"
                value={props.query}
                onInput={(e) => {
                    props.onQuery(e.currentTarget.value);
                    setPicked(0);
                    setOpen(true);
                }}
                onClick={show}
                onBlur={() => setOpen(false)}
                onKeyDown={(e) => {
                    if (e.isComposing) return;
                    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                        e.preventDefault();
                        if (!open()) show();
                        else move(e.key === 'ArrowDown' ? 1 : -1);
                    } else if (e.key === 'Enter' && open() && !e.metaKey && !e.ctrlKey) {
                        e.preventDefault();
                        const command = found()[current()];
                        if (command) run(command);
                    } else if (e.key === 'Tab' && !e.shiftKey && open() && found()[current()]?.complete !== undefined) {
                        e.preventDefault();
                        run(found()[current()]);
                    } else if (e.key === 'Escape' && open()) {
                        // a second press empties the field, as a search field does
                        e.preventDefault();
                        setOpen(false);
                    }
                }}
            />
            {/* held at both ends, so that it is centred whatever its type's line height */}
            <kbd class="pointer-events-none absolute inset-y-1 right-1 flex items-center rounded-sm border border-border px-[7px] type-code-sm text-muted">
                {Key.Search}
            </kbd>
            <Show when={open()}>
                <div
                    id={LIST}
                    role="listbox"
                    aria-label="Commands"
                    class="absolute top-[30px] right-0 z-50 max-h-[min(420px,70vh)] w-[420px] overflow-auto rounded-md border border-border-strong bg-raised p-1 motion-safe:animate-pop"
                    // a press here must not take the focus, which would close the list
                    onPointerDown={(e) => e.preventDefault()}
                >
                    <Show when={!found().length}>
                        <EmptyState class="px-2 py-1">Nothing matches</EmptyState>
                    </Show>
                    <For each={groups()} keyed={(group) => group.name}>
                        {(group) => (
                            // biome-ignore lint/a11y/useSemanticElements: a group of options, not a form's fieldset
                            <div role="group" aria-label={group().name}>
                                <p class="px-2 pt-1.5 pb-1 type-label text-faint" aria-hidden="true">{group().name}</p>
                                <For each={group().items} keyed={(item) => item.command.id}>
                                    {(item) => (
                                        // biome-ignore lint/a11y/useFocusableInteractive: the focus stays in the search field, which picks options with the arrow keys and aria-activedescendant
                                        // biome-ignore lint/a11y/useKeyWithClickEvents: the focus stays in the search field, which picks options with the arrow keys and aria-activedescendant
                                        <div
                                            id={optionId(item().index)}
                                            role="option"
                                            aria-selected={item().index === current() ? 'true' : 'false'}
                                            class="flex h-[30px] cursor-pointer items-center gap-2 rounded-sm px-2 aria-selected:bg-selected"
                                            onPointerMove={() => setPicked(item().index)}
                                            onClick={() => run(item().command)}
                                        >
                                            {item().command.method ? <MethodTag method={item().command.method!} width="sm"/> : null}
                                            <span class="min-w-0 flex-1 truncate">{item().command.label}</span>
                                            <span class="max-w-[40%] flex-none truncate type-small text-faint">{item().command.hint}</span>
                                        </div>
                                    )}
                                </For>
                            </div>
                        )}
                    </For>
                    <Show when={!props.query}>
                        <p class="px-2 pt-2 pb-1 type-small text-faint">Type /req to find a request, or /tabs an open tab</p>
                    </Show>
                </div>
            </Show>
        </div>
    );
}
