import {createEffect, createSignal, flush, For, Show} from "solid-js";
import {Portal} from "@solidjs/web";
import {onEscape} from "../../escape";
import {Icon} from "../../icons/Icon";
import {shownModal} from "../Modal";
import {type MenuItem, SEPARATOR} from "./ContextMenu.types";


/** host is where the menu is drawn: an open modal dialog, or else the page. */
/** button is the one that opened it, if one did: pressing it again closes the menu. */
const [menu, setMenu] = createSignal<{x: number; y: number; items: MenuItem[]; above: boolean; host: Element; button?: Element} | null>(null);

let box: HTMLDivElement | undefined;
let opener: HTMLElement | null = null; // gets the focus back

const EDGE = 8; // the least space between the menu and the window's edge

function close() {
    if (!menu()) return;
    setMenu(null);
    flush();
    opener?.focus({preventScroll: true});
}

/** Show a menu at a point in the window. Render <ContextMenu/> once in the app. */
export function openContextMenu(x: number, y: number, items: MenuItem[]) {
    show(x, y, items);
}

/**
 * Show a button's menu under it, or close it if that button's menu is open.
 * With `above`, it goes over the button, their right edges in line, for a button at the window's foot.
 */
export function toggleContextMenu(button: Element, items: MenuItem[], above = false) {
    if (menu()?.button === button) {
        close();
        return;
    }
    const box = button.getBoundingClientRect();
    if (above) show(box.right, box.top - 4, items, button, true);
    else show(box.left, box.bottom + 4, items, button);
}

/** With `above`, the point is the menu's bottom right corner, not its top left one. */
function show(x: number, y: number, items: MenuItem[], button?: Element, above = false) {
    close();
    opener = document.activeElement as HTMLElement | null;
    // A modal dialog is drawn above the page, and leaves the rest of it dead to
    // the pointer and keys: the menu of something in it must be drawn in it.
    const host = shownModal() ?? document.body;
    setMenu({x, y, items, above, host, button});
    flush(); // it must be on screen to be measured and focused
    if (!box) return;
    const left = above ? x - box.offsetWidth : x;
    const top = above ? y - box.offsetHeight : y;
    box.style.left = `${Math.max(EDGE, Math.min(left, window.innerWidth - box.offsetWidth - EDGE))}px`;
    box.style.top = `${Math.max(EDGE, Math.min(top, window.innerHeight - box.offsetHeight - EDGE))}px`;
    box.focus({preventScroll: true});
}

function onKey(e: KeyboardEvent) {
    const list = Array.from(box!.querySelectorAll<HTMLButtonElement>('[role="menuitem"]:not(:disabled)'));
    const index = list.indexOf(document.activeElement as HTMLButtonElement);
    const step = {ArrowDown: index + 1, ArrowUp: index < 0 ? -1 : index - 1, Home: 0, End: -1}[e.key];
    if (step !== undefined) {
        list[(step + list.length) % list.length]?.focus();
    } else if (e.key === 'Tab') {
        close();
    } else if (e.key.length === 1 && e.key !== ' ') {
        const after = [...list.slice(index + 1), ...list.slice(0, index + 1)];
        after.find((item) => item.textContent?.toLowerCase().startsWith(e.key.toLowerCase()))?.focus();
    } else {
        return; // Enter and Space press the focused button
    }
    e.preventDefault();
    e.stopPropagation();
}

export function ContextMenu() {
    const withIcons = () => menu()?.items.some((item) => typeof item === 'object' && 'icon' in item && !!item.icon) ?? false;
    // While open, anything else that happens to the window closes it.
    createEffect(
        () => menu() !== null,
        (isOpen) => {
            if (!isOpen) return;
            const outside = (e: Event) => { if (!box?.contains(e.target as Node)) close(); };
            // A press on the menu's own button is left to its click, which closes the menu.
            // Closing it here would have that click open it again.
            const press = (e: Event) => { if (!menu()?.button?.contains(e.target as Node)) outside(e); };
            const endEscape = onEscape(close);
            document.addEventListener('pointerdown', press, true);
            document.addEventListener('wheel', outside, true);
            window.addEventListener('resize', close);
            window.addEventListener('blur', close);
            return () => {
                endEscape();
                document.removeEventListener('pointerdown', press, true);
                document.removeEventListener('wheel', outside, true);
                window.removeEventListener('resize', close);
                window.removeEventListener('blur', close);
            };
        },
    );

    return (
        <Show when={menu()}>
            {(current) => (
                <Portal mount={current().host}>
                <div
                    ref={(el) => { box = el; }}
                    role="menu"
                    tabindex={-1}
                    class={['fixed z-overlay flex min-w-50 flex-col rounded-md border border-border-strong bg-raised p-1 outline-none', current().above ? 'motion-safe:animate-slide-up' : 'motion-safe:animate-pop']}
                    onKeyDown={onKey}
                >
                    <For each={current().items}>
                        {(item) =>
                            item === SEPARATOR ? (
                                // biome-ignore lint/a11y/useSemanticElements: the separator of a role="menu", as the ARIA menu pattern draws it
                                <div role="separator" class="mx-2 my-1 h-px bg-border-strong"/>
                            ) : 'heading' in item ? (
                                <div role="presentation" class="max-w-60 truncate px-2 py-1 type-label-sm text-muted">{item.heading}</div>
                            ) : (
                                <button
                                    type="button"
                                    role="menuitem"
                                    tabindex={-1}
                                    disabled={item.disabled}
                                    class={[
                                        'flex h-7.25 w-full flex-none items-center justify-between gap-6 rounded-sm px-2 text-left type-menu whitespace-nowrap outline-none focus:bg-selected disabled:cursor-default disabled:opacity-40',
                                        item.danger ? 'text-danger' : 'text-foreground',
                                    ]}
                                    // one highlight at a time, whether from the mouse or the keys
                                    onPointerMove={(e) => e.currentTarget.focus({preventScroll: true})}
                                    onClick={() => {
                                        close(); // first, so the action starts from the opener
                                        item.run();
                                    }}
                                >
                                    <span class="flex items-center gap-2">
                                        {/* an item with no icon keeps its label in line with those that have one */}
                                        <Show when={item.icon} fallback={<Show when={withIcons()}><span class="size-3.5 flex-none"/></Show>}>
                                            {(name) => (
                                                <Icon name={name()} size="sm" class="opacity-70"/>
                                            )}
                                        </Show>
                                        {item.label}
                                    </span>
                                    <Show when={item.shortcut}><span class="type-menu-code text-faint" aria-hidden="true">{item.shortcut}</span></Show>
                                </button>
                            )
                        }
                    </For>
                </div>
                </Portal>
            )}
        </Show>
    );
}
