import {createSignal, Show} from "solid-js";
import {Disclosure} from "../Disclosure";
import type {PanelProps} from "./Panel.types";
import {headings, sizes} from "./Panel.styles";

/**
 * A card with a header, one of several stacked in a column. `foldable` makes the
 * title a button that folds it to its header: give it when the column holds
 * more than one. Its children fill the body; a list in it scrolls itself.
 * `open` and `onToggle` let the column know, to give the room to the others.
 */
export function Panel(props: PanelProps) {
    const [ownOpen, setOwnOpen] = createSignal(true);
    const open = () => !props.foldable || (props.open ?? ownOpen());
    const toggle = () => {
        const next = !open();
        setOwnOpen(next);
        props.onToggle?.(next);
    };
    const body = () => `${props.id}-body`;

    return (
        <section class={['flex flex-col overflow-hidden rounded-md border border-border bg-surface', open() ? sizes[props.size ?? 'auto'] : 'flex-none']} aria-labelledby={props.id}>
            <div class={['flex min-h-10 flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2', {'border-b border-border': open()}]}>
                <h2 id={props.id} class={['flex min-w-0', headings[props.heading ?? 'subtitle']]}>
                    <Show when={props.foldable} fallback={props.title}>
                        <Disclosure open={open()} controls={body()} onToggle={toggle}>
                            <span class="truncate">{props.title}</span>
                        </Disclosure>
                    </Show>
                </h2>
                {props.actions}
            </div>
            {/* a class, not the hidden attribute, which flex would override */}
            <div id={body()} class={['min-h-0 flex-1 flex-col', open() ? 'flex' : 'hidden']}>
                {props.children}
            </div>
        </section>
    );
}
