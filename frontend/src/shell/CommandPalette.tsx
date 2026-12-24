import {createEffect, createMemo, createSignal, flush, For, onSettled, Show} from "solid-js";
import {findCommands, type Command, type CommandGroup} from "./commands";
import {Bar, EmptyState, Floating, Icon, IconName, Input, Kbd, listRow, MethodTag, onEscape, shownModal, Text} from "../design-system";
import {Key} from "./shortcuts";

const LIST = 'command-list';

// the keys the list answers to, along its foot
const keys = [['↑↓', 'Move'], ['↵', 'Open'], ['Esc', 'Close'], ['/', 'Commands']];
const optionId = (index: number) => `${LIST}-${index}`;

/**
 * The top bar's search field. What is typed finds requests and commands in the
 * box that opens around the field, and filters the sidebar to what matches there. The focus
 * stays in the field: the arrows move through the list, Enter runs, and Escape
 * closes the search. Starting with
 * "/" picks a group to look in; Tab or Enter completes its name.
 */
export function CommandPalette(props: {query: string; onQuery: (query: string) => void}) {
    let root!: HTMLDivElement;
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

    /** Closes the search: the list goes and the field is emptied. */
    const dismiss = () => {
        setOpen(false);
        props.onQuery(''); // or the sidebar would stay filtered
        input.blur();
    };

    // The field closes the list as it loses the focus. The list can also be open without the focus
    // in the field, so Escape and a press elsewhere close it by themselves.
    createEffect(open, (isOpen) => {
        if (!isOpen) return;
        const outside = (e: Event) => { if (!root.contains(e.target as Node)) setOpen(false); };
        const endEscape = onEscape(dismiss);
        document.addEventListener('pointerdown', outside, true);
        return () => {
            endEscape();
            document.removeEventListener('pointerdown', outside, true);
        };
    });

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
        // Opening, the field starts to grow, then its box fades in around it, and both end together; closing, the box goes at once and the field shrinks back
        <div ref={root} class={['relative motion-safe:transition-[width] motion-safe:duration-grow motion-safe:ease-in-out [--wails-draggable:no-drag]', open() ? 'w-115' : 'w-100']}>
            <Show when={open()}>
                <Floating
                    around
                    // its own width, 5px past the grown field on each side, its edge included, and centred by a margin of half
                    // of it, so that it neither moves nor is resized as the field grows
                    class="absolute -top-px left-1/2 -ml-58.75 flex max-h-[min(460px,75vh)] w-117.5 flex-col"
                    // a press here must not take the focus, which would close the list
                    onPointerDown={(e) => e.preventDefault()}
                >
                    {/* the field's place, which is drawn over it */}
                    <Bar edge="bottom" class="-mx-1 -mt-1 h-8.75 flex-none"/>
                    <div id={LIST} role="listbox" aria-label="Commands" class="min-h-0 flex-1 overflow-auto pb-1">
                        <Show when={!found().length}>
                            <EmptyState class="px-2 py-1">Nothing matches</EmptyState>
                        </Show>
                        <For each={groups()} keyed={(group) => group.name}>
                            {(group) => (
                                // biome-ignore lint/a11y/useSemanticElements: a group of options, not a form's fieldset
                                <div role="group" aria-label={group().name}>
                                    <Text as="p" variant="label" tone="faint" class="px-2 pt-2 pb-1" aria-hidden="true">{group().name}</Text>
                                    <For each={group().items} keyed={(item) => item.command.id}>
                                        {(item) => (
                                            // biome-ignore lint/a11y/useFocusableInteractive: the focus stays in the search field, which picks options with the arrow keys and aria-activedescendant
                                            // biome-ignore lint/a11y/useKeyWithClickEvents: the focus stays in the search field, which picks options with the arrow keys and aria-activedescendant
                                            <div
                                                id={optionId(item().index)}
                                                role="option"
                                                aria-selected={item().index === current() ? 'true' : 'false'}
                                                class={['flex items-center gap-2', listRow('option', 'selected')]}
                                                onPointerMove={() => setPicked(item().index)}
                                                onClick={() => run(item().command)}
                                            >
                                                {item().command.method ? <MethodTag method={item().command.method!} width="sm"/> : null}
                                                {item().command.icon ? <Icon name={item().command.icon!} size="sm" tone="muted" quiet/> : null}
                                                <span class="min-w-0 flex-1 truncate">{item().command.label}</span>
                                                <Text variant="small" tone="faint" class="max-w-[40%] flex-none truncate">{item().command.hint}</Text>
                                            </div>
                                        )}
                                    </For>
                                </div>
                            )}
                        </For>
                    </div>
                    {/* out over the box's padding, so that its line runs from edge to edge */}
                    <Bar edge="top" class="-mx-1 -mb-1 flex flex-none gap-5 px-3 py-0.5">
                        <For each={keys}>{([key, what]) => <Text variant="small" tone="muted">{key} {what}</Text>}</For>
                    </Bar>
                </Floating>
            </Show>
            {/* after the box and in its layer, so drawn over it. It drops 4px as the box opens around it, or the
                box would leave the window */}
            <div class={['relative motion-safe:transition-[top] motion-safe:duration-grow motion-safe:ease-in-out', open() ? 'top-1 z-overlay' : 'top-0']}>
                <Input
                    ref={input}
                    type="search"
                    role="combobox"
                    search
                    iconRoom
                    class="pr-14"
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
                    onClick={() => {
                        input.focus(); // a click need not have brought it
                        show();
                    }}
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
                        } else if (e.key === 'Escape') {
                            // the list is closed, or it would have taken the key
                            e.preventDefault();
                            dismiss();
                        }
                    }}
                />
                <Icon name={IconName.Search} size="sm" tone="muted" quiet class="pointer-events-none absolute inset-y-0 left-2.5 my-auto"/>
                {/* held at both ends, so that it is centred whatever its type's line height */}
                <Kbd class="pointer-events-none absolute inset-y-1 right-1 flex items-center">{open() ? 'Esc' : Key.Search}</Kbd>
            </div>
        </div>
    );
}
