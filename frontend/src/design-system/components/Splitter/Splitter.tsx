import {createSignal, onSettled} from "solid-js";
import {base, orientations} from "./Splitter.styles";
import type {SplitterProps} from "./Splitter.types";

const STEP = 16;

/**
 * A draggable divider. Vertical, it sets the width of the element before it;
 * horizontal, the height of the element after it, a panel at the bottom that
 * grows upward. Place it between the two sides; it takes no layout size when
 * its track or margins absorb it.
 */
export function Splitter(props: SplitterProps) {
    let el!: HTMLDivElement;
    let drag: {at: number; size: number} | undefined;
    const [size, setSize] = createSignal({now: 0, max: 0});

    const across = () => props.orientation === 'horizontal';
    const sized = () => (across() ? el.nextElementSibling! : el.previousElementSibling!);
    const current = () => (across() ? sized().getBoundingClientRect().height : sized().getBoundingClientRect().width);
    const room = () => (across() ? el.parentElement!.clientHeight : el.parentElement!.clientWidth);
    const limit = () => Math.max(props.min, Math.min(props.max ?? Infinity, room() - props.reserve));
    const resize = (to: number) => props.onResize(Math.round(Math.min(limit(), Math.max(props.min, to))));
    // A pointer's place along the axis. Moving right widens the element before
    // a vertical divider; moving up heightens the one after a horizontal one.
    const place = (e: PointerEvent) => (across() ? -e.clientY : e.clientX);

    onSettled(() => {
        const observer = new ResizeObserver(() => setSize({now: Math.round(current()), max: Math.round(limit())}));
        observer.observe(sized());
        observer.observe(el.parentElement!);
        return () => observer.disconnect();
    });

    return (
        // biome-ignore lint/a11y/useSemanticElements: a separator dragged to resize, which an hr cannot be
        <div
            ref={el}
            role="separator"
            // out of the Tab order, which goes from field to field
            tabindex={-1}
            aria-orientation={across() ? 'horizontal' : 'vertical'}
            aria-label={props.label}
            aria-valuenow={size().now}
            aria-valuemin={props.min}
            aria-valuemax={size().max}
            class={[base, orientations[props.orientation ?? 'vertical']]}
            onPointerDown={(e) => {
                if (e.button !== 0) return;
                // No text selection, and no focus: a mouse drag must not leave the
                // divider highlighted.
                e.preventDefault();
                el.setPointerCapture(e.pointerId);
                drag = {at: place(e), size: current()};
            }}
            onPointerMove={(e) => { if (drag) resize(drag.size + place(e) - drag.at); }}
            onLostPointerCapture={() => { drag = undefined; }}
            onDblClick={() => props.onReset()}
            onKeyDown={(e) => {
                const grow = across() ? 'ArrowUp' : 'ArrowRight';
                const shrink = across() ? 'ArrowDown' : 'ArrowLeft';
                if (e.key === 'Enter') props.onReset();
                else if (e.key === shrink) resize(current() - STEP);
                else if (e.key === grow) resize(current() + STEP);
                else if (e.key === 'Home') resize(props.min);
                else if (e.key === 'End') resize(limit());
                else return;
                e.preventDefault();
            }}
        />
    );
}
