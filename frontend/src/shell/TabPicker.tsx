import {createEffect, createMemo, createSignal, flush, For, Show} from "solid-js";
import {EmptyState, Floating, Icon, IconName, Input, listRow, onEscape, StripButton} from "../design-system";
import {plural} from "../lib/format";
import {search} from "../lib/search";
import {TabLead, TabStatus} from "./TabParts";
import {type StripTab, stripKey, stripName, stripTabs} from "./tabStrip";

const LIST = 'open-tabs';
const optionId = (index: number) => `${LIST}-${index}`;

/**
 * How many tabs are open, and a list of them to pick from, which what is typed
 * filters. The focus stays in the field: the arrows move through the list, and
 * Enter shows a tab.
 */
export function TabPicker(props: {isShown: (tab: StripTab) => boolean; onPick: (tab: StripTab) => void}) {
    let root!: HTMLDivElement;
    let button!: HTMLButtonElement;
    let field!: HTMLInputElement;
    const [open, setOpen] = createSignal(false);
    const [query, setQuery] = createSignal('');
    const [picked, setPicked] = createSignal(0);
    const found = createMemo(() => {
        const all = stripTabs().map((tab) => ({tab, label: stripName(tab), also: tab.request && `${tab.request.method} ${tab.request.url}`}));
        return search(all, query()).map(({tab}) => tab);
    });
    // the list can shrink under the highlight
    const current = () => Math.min(picked(), found().length - 1);

    const show = () => {
        setQuery('');
        setPicked(Math.max(0, stripTabs().findIndex((tab) => props.isShown(tab))));
        setOpen(true);
        flush(); // the field and the list must exist before they are used
        field.focus();
        document.getElementById(optionId(current()))?.scrollIntoView({block: 'nearest'});
    };
    const close = () => {
        setOpen(false);
        button.focus();
    };
    const pick = (tab: StripTab) => {
        setOpen(false);
        props.onPick(tab);
    };
    const move = (step: number) => {
        const length = found().length;
        if (!length) return;
        setPicked((current() + step + length) % length);
        flush(); // the highlight is read back below
        document.getElementById(optionId(current()))?.scrollIntoView({block: 'nearest'});
    };

    createEffect(open, (isOpen) => {
        if (!isOpen) return;
        const outside = (e: Event) => { if (!root.contains(e.target as Node)) setOpen(false); };
        const endEscape = onEscape(close);
        document.addEventListener('pointerdown', outside, true);
        return () => {
            endEscape();
            document.removeEventListener('pointerdown', outside, true);
        };
    });

    return (
        // over the line after New tab, which would double the button's own
        <div ref={root} class="relative -ml-px flex flex-none">
            <StripButton
                ref={button}
                edge="left"
                class="px-3 whitespace-nowrap"
                title="List the open tabs"
                aria-haspopup="listbox"
                aria-expanded={open() ? 'true' : 'false'}
                onClick={() => (open() ? close() : show())}
            >
                {plural(stripTabs().length, 'tab')}
                <Icon name={IconName.CaretDown} size="xs"/>
            </StripButton>
            <Show when={open()}>
                <Floating class="absolute top-full right-0 mt-1 flex max-h-[min(400px,60vh)] w-80 flex-col gap-1">
                    <Input
                        ref={field}
                        type="text"
                        role="combobox"
                        search
                        class="flex-none pr-3"
                        placeholder="Filter tabs"
                        aria-label="Filter tabs"
                        aria-expanded="true"
                        aria-controls={LIST}
                        aria-activedescendant={found().length ? optionId(current()) : undefined}
                        spellcheck="false"
                        value={query()}
                        onInput={(e) => {
                            setQuery(e.currentTarget.value);
                            setPicked(0);
                        }}
                        onKeyDown={(e) => {
                            if (e.isComposing) return;
                            if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                                e.preventDefault();
                                move(e.key === 'ArrowDown' ? 1 : -1);
                            } else if (e.key === 'Enter') {
                                e.preventDefault();
                                const tab = found()[current()];
                                if (tab) pick(tab);
                            } else if (e.key === 'Tab') {
                                e.preventDefault();
                                close();
                            }
                        }}
                    />
                    <div
                        id={LIST}
                        role="listbox"
                        aria-label="Open tabs"
                        class="min-h-0 flex-1 overflow-auto"
                        // a press here must not take the focus from the field
                        onMouseDown={(e) => e.preventDefault()}
                    >
                        <Show when={!found().length}><EmptyState class="px-2 py-1">No tab matches.</EmptyState></Show>
                        <For each={found()} keyed={stripKey}>
                            {(tab, index) => (
                                // biome-ignore lint/a11y/useFocusableInteractive: the focus stays in the filter field, which picks options with the arrow keys and aria-activedescendant
                                // biome-ignore lint/a11y/useKeyWithClickEvents: the focus stays in the filter field, which picks options with the arrow keys and aria-activedescendant
                                <div
                                    id={optionId(index())}
                                    role="option"
                                    aria-selected={index() === current() ? 'true' : 'false'}
                                    class={['flex items-center gap-2', listRow('option', 'selected')]}
                                    title={tab().request?.url}
                                    onPointerMove={() => setPicked(index())}
                                    onClick={() => pick(tab())}
                                >
                                    <TabLead tab={tab()} column/>
                                    <span class="min-w-0 flex-1 truncate">{stripName(tab())}</span>
                                    <TabStatus tab={tab()}/>
                                </div>
                            )}
                        </For>
                    </div>
                </Floating>
            </Show>
        </div>
    );
}
