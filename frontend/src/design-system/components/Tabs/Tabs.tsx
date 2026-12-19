import {For} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import {StatusDot} from "../StatusDot";
import type {TabsProps} from "./Tabs.types";
import {statusLooks} from "./Tabs.styles";

/** Arrow, Home and End navigation for a role="tablist". Returns the next index. */
export function tabKey(e: KeyboardEvent, index: number, length: number, vertical = false): number | undefined {
    const [back, forward] = vertical ? ['ArrowUp', 'ArrowDown'] : ['ArrowLeft', 'ArrowRight'];
    const next = {[forward]: index + 1, [back]: index - 1, Home: 0, End: length - 1}[e.key];
    if (next === undefined) return undefined;
    e.preventDefault();
    const target = (next + length) % length;
    const list = (e.currentTarget as HTMLElement).closest('[role="tablist"]');
    list?.querySelectorAll<HTMLElement>('[role="tab"]')[target]?.focus();
    return target;
}

/** The id that ties a tab to its panel. */
export const panelId = (name: string, id: string) => `${name}-${id}`;

/** Panels are the caller's: give each one id={panelId(name, tab.id)}. */
export function Tabs<T extends string>(props: TabsProps<T>) {
    const buttonClass = () => {
        if (props.boxed) {
            return 'focus-ring flex flex-1 items-center justify-center gap-1 border-r border-border bg-pane text-muted last:border-r-0 aria-selected:bg-surface aria-selected:text-foreground';
        }
        if (props.attached) {
            // the selected tab overlaps the editor's top border by 1px (-mb-px) and covers it with
            // the editor's own ground and outline, so the two read as one shape; z-raised keeps it above the editor
            return 'focus-ring relative z-raised -mb-px rounded-t-md border border-transparent px-3 py-0.5 text-muted hover:text-foreground aria-selected:border-border aria-selected:border-b-field aria-selected:bg-field aria-selected:text-foreground';
        }
        return [
            'focus-ring rounded-md',
            'text-muted aria-selected:bg-selected aria-selected:text-foreground',
            props.vertical ? 'flex items-center gap-2 px-3 py-1 text-left' : 'px-2 py-0.5',
        ];
    };
    const listClass = () => {
        if (props.boxed) return 'h-bar flex-none border-b border-border';
        if (props.attached) {
            // inset from the editor's rounded corner; while the editor right after the tabs has
            // the focus (CodeEditor's quietFocus), the selected tab's border goes to full strength
            // with the editor's, leaving the bottom, which joins the editor, as it is
            return 'flex-none px-2 [&:has(+*_.cm-focused)>[aria-selected=true]]:border-x-border-strong [&:has(+*_.cm-focused)>[aria-selected=true]]:border-t-border-strong';
        }
        if (props.vertical) return 'h-full flex-col gap-1';
        return 'flex-wrap';
    };
    return (
        <div
            class={['flex', listClass()]}
            role="tablist"
            aria-label={props.label}
            aria-orientation={props.vertical ? 'vertical' : 'horizontal'}
        >
            <For each={props.tabs} keyed={(tab) => tab.id}>
                {(tab, index) => (
                    <button
                        type="button"
                        role="tab"
                        class={[buttonClass(), {'flex items-center': !!tab().dot, 'relative mt-auto before:absolute before:inset-x-0 before:-top-1 before:border-t before:border-border': props.vertical && !!tab().end}]}
                        title={tab().status?.label}
                        aria-selected={props.value === tab().id ? 'true' : 'false'}
                        aria-controls={panelId(props.name, tab().id)}
                        tabindex={props.value === tab().id ? 0 : -1}
                        onClick={() => props.onChange(tab().id)}
                        onKeyDown={(e) => {
                            const next = tabKey(e, index(), props.tabs.length, props.vertical);
                            if (next !== undefined) props.onChange(props.tabs[next].id);
                        }}
                    >
                        {tab().icon ? (
                            <Icon name={tab().icon!} size="sm" class="opacity-70"/>
                        ) : null}
                        {tab().label}
                        {tab().count ? (
                            tab().status
                                ? <span class={['ml-1 rounded-full px-2', statusLooks[tab().status!.variant]]}>{tab().count}</span>
                                : ` ${tab().count}`
                        ) : null}
                        {tab().dot ? <span class="ml-1 flex"><StatusDot variant="success" label={tab().dot}/></span> : null}
                        {tab().status ? <span class="sr-only"> ({tab().status!.label})</span> : null}
                        {tab().tick ? (
                            <span class="ml-auto flex" role="img" aria-label={tab().tick}><Icon name={IconName.CheckBold} size="sm" class="text-accent"/></span>
                        ) : null}
                    </button>
                )}
            </For>
        </div>
    );
}
