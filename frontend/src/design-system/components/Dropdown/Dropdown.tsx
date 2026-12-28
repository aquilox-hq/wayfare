import {createEffect, createSignal, flush, For, Show} from "solid-js";
import {onEscape} from "../../escape";
import {Icon, IconName} from "../../icons/Icon";
import {Separator} from "../../primitives/Separator";
import type {DropdownProps, Option} from "./Dropdown.types";
import {row, sizes} from "./Dropdown.styles";

const ITEM = 34; // option height plus the gap after it, in px, used to decide whether the menu fits below
const RULE = 5; // the line over a choice of nothing, with the gap after it
const ACTION = 39; // the action's height, with its line and the gaps around it

/**
 * Pick one of a short list. Enter, Space or the arrows open it; arrows, Home,
 * End and letters move; Enter picks; Escape, Tab or a click elsewhere close it.
 */
export function Dropdown<T extends string>(props: DropdownProps<T>) {
    // Where the menu is drawn. Fixed to the window, so a scrolling pane cannot clip it.
    const [menu, setMenu] = createSignal<{left: string; top: string; 'min-width': string} | null>(null);
    let root!: HTMLDivElement;
    let trigger!: HTMLButtonElement;

    // what the keys move through: the options, then the action
    const items = () => Array.from(root.querySelectorAll<HTMLButtonElement>('[role="option"], [data-action]'));
    const selected = () => props.options.find((o) => o.value === props.value);
    const optionClass = (option?: Option<T>) => [option?.class, {'text-muted': option?.none}];
    // a choice of nothing is ruled off only from choices that come before it
    const ruled = (option: Option<T>) => option.none && props.options.length > 1;

    function open() {
        const box = trigger.getBoundingClientRect();
        const height = props.options.length * ITEM + 6 + (props.options.some(ruled) ? RULE : 0) + (props.action ? ACTION : 0); // 6 is padding and border, less one gap
        const below = box.bottom + 4 + height <= window.innerHeight;
        setMenu({
            left: `${box.left}px`,
            top: `${below ? box.bottom + 4 : box.top - 4 - height}px`,
            'min-width': `${box.width}px`,
        });
        flush(); // the options must exist before one can be focused
        items()[Math.max(0, props.options.findIndex((o) => o.value === props.value))]?.focus();
    }

    function close(refocus = true) {
        setMenu(null);
        if (refocus) trigger.focus();
    }

    // While open, a click elsewhere or a window resize closes the menu.
    createEffect(
        () => menu() !== null,
        (isOpen) => {
            if (!isOpen) return;
            const outside = (e: Event) => { if (!root.contains(e.target as Node)) close(false); };
            const resize = () => close(false);
            const endEscape = onEscape(close);
            document.addEventListener('pointerdown', outside);
            window.addEventListener('resize', resize);
            return () => {
                endEscape();
                document.removeEventListener('pointerdown', outside);
                window.removeEventListener('resize', resize);
            };
        },
    );

    function onMenuKey(e: KeyboardEvent) {
        const list = items();
        const index = list.indexOf(document.activeElement as HTMLButtonElement);
        const step = {ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: list.length - 1}[e.key];
        if (step !== undefined) {
            e.preventDefault();
            list[(step + list.length) % list.length].focus();
        } else if (e.key === 'Tab') {
            close();
        } else if (e.key.length === 1 && e.key !== ' ') {
            const after = [...list.slice(index + 1), ...list.slice(0, index + 1)];
            after.find((item) => item.textContent?.toLowerCase().startsWith(e.key.toLowerCase()))?.focus();
        }
    }

    return (
        <div ref={root} class={['inline-flex', props.class]}>
            <button
                ref={trigger}
                type="button"
                disabled={props.disabled}
                class={[
                    'focus-ring flex w-full items-center justify-between gap-2 text-left disabled:cursor-not-allowed disabled:opacity-40',
                    props.joined ? 'h-full rounded-l-md-inset border-r border-border px-3'
                        : ['rounded-md border', sizes[props.size ?? 'md'], props.ghost ? 'border-transparent bg-transparent px-2 hover:bg-selected aria-expanded:bg-selected' : 'border-border px-3'],
                    props.buttonClass ?? (props.joined ? 'bg-transparent' : !props.ghost && 'bg-field'),
                ]}
                aria-label={`${props.label}: ${props.value}`}
                // an icon says what is chosen only to those who know it
                title={props.icon ? props.label : undefined}
                aria-haspopup="listbox"
                aria-expanded={menu() ? 'true' : 'false'}
                onClick={() => (menu() ? close() : open())}
                onKeyDown={(e) => {
                    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                        e.preventDefault();
                        open();
                    }
                }}
            >
                <Show when={selected()?.icon ?? props.icon}>
                    {(icon) => (
                        <Icon name={icon()} size="sm" class="-mr-0.5 text-muted"/>
                    )}
                </Show>
                <span class={['min-w-0 flex-1 truncate', optionClass(selected())]}>{props.value}</span>
                {/* the button's own label is read out in place of what is in it */}
                <Show when={selected()?.alert}>
                    {(alert) => <Icon name={alert().icon} size="sm" tone="danger"/>}
                </Show>
                <Icon name={IconName.CaretDown} size="xs" class="text-muted"/>
            </button>
            <Show when={menu()}>
                {(position) => (
                    <div class="fixed z-overlay flex flex-col gap-1 rounded-md border border-border-strong bg-raised p-1 motion-safe:animate-pop" style={position()}>
                        <div role="listbox" aria-label={props.label} class="flex flex-col gap-1" onKeyDown={onMenuKey}>
                            <For each={props.options}>
                                {(option) => (
                                    <>
                                        <Show when={ruled(option)}>
                                            <Separator/>
                                        </Show>
                                        <button
                                            type="button"
                                            role="option"
                                            tabindex={-1}
                                            class={[row, 'justify-between gap-4']}
                                            aria-selected={option.value === props.value ? 'true' : 'false'}
                                            onClick={() => {
                                                props.onChange(option.value);
                                                close();
                                            }}
                                        >
                                            <span class="flex items-center gap-2">
                                                <Show when={option.icon}>
                                                    {(icon) => <Icon name={icon()} size="sm" class="text-muted"/>}
                                                </Show>
                                                <span class={optionClass(option)}>{option.value}</span>
                                            </span>
                                            <span class="flex items-center gap-2">
                                                <Show when={option.alert}>
                                                    {(alert) => (
                                                        <>
                                                            <Icon name={alert().icon} size="sm" tone="danger"/>
                                                            <span class="sr-only">{alert().label}</span>
                                                        </>
                                                    )}
                                                </Show>
                                                <Icon name={IconName.CheckBold} size="xs" class={{invisible: option.value !== props.value}}/>
                                            </span>
                                        </button>
                                    </>
                                )}
                            </For>
                        </div>
                        {/* after the listbox, not in it, as a listbox may hold only options */}
                        <Show when={props.action}>
                            {(action) => (
                                <div class="border-t border-border pt-1">
                                    <button
                                        type="button"
                                        data-action
                                        tabindex={-1}
                                        class={[row, 'gap-2']}
                                        onClick={() => {
                                            // closed first, so that focus is on the trigger, where a dialog returns it
                                            close();
                                            action().run();
                                        }}
                                        onKeyDown={onMenuKey}
                                    >
                                        <Icon name={action().icon} size="sm" class="text-muted"/>
                                        {action().label}
                                    </button>
                                </div>
                            )}
                        </Show>
                    </div>
                )}
            </Show>
        </div>
    );
}
