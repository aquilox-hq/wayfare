import {createSignal, onSettled} from "solid-js";
import type {SplitterProps} from "./Splitter.types";

const STEP = 16;

/**
 * A draggable divider that sets the width of the element before it. Place it
 * between the two sides; it takes no layout width when its column or margins
 * absorb it.
 */
export function Splitter(props: SplitterProps) {
    let el!: HTMLDivElement;
    let drag: {x: number; width: number} | undefined;
    const [size, setSize] = createSignal({now: 0, max: 0});

    const width = () => el.previousElementSibling!.getBoundingClientRect().width;
    const limit = () => Math.max(props.min, Math.min(props.max ?? Infinity, el.parentElement!.clientWidth - props.reserve));
    const resize = (to: number) => props.onResize(Math.round(Math.min(limit(), Math.max(props.min, to))));

    onSettled(() => {
        const observer = new ResizeObserver(() => setSize({now: Math.round(width()), max: Math.round(limit())}));
        observer.observe(el.previousElementSibling!);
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
            aria-orientation="vertical"
            aria-label={props.label}
            aria-valuenow={size().now}
            aria-valuemin={props.min}
            aria-valuemax={size().max}
            class="focus-ring relative z-raised -mx-1 w-2 flex-none cursor-col-resize touch-none after:absolute after:inset-0 after:mx-auto after:w-0.5 hover:after:bg-border-strong active:after:bg-accent"
            onPointerDown={(e) => {
                if (e.button !== 0) return;
                // No text selection, and no focus: a mouse drag must not leave the
                // divider highlighted.
                e.preventDefault();
                el.setPointerCapture(e.pointerId);
                drag = {x: e.clientX, width: width()};
            }}
            onPointerMove={(e) => { if (drag) resize(drag.width + e.clientX - drag.x); }}
            onLostPointerCapture={() => { drag = undefined; }}
            onDblClick={() => props.onReset()}
            onKeyDown={(e) => {
                if (e.key === 'Enter') props.onReset();
                else if (e.key === 'ArrowLeft') resize(width() - STEP);
                else if (e.key === 'ArrowRight') resize(width() + STEP);
                else if (e.key === 'Home') resize(props.min);
                else if (e.key === 'End') resize(limit());
                else return;
                e.preventDefault();
            }}
        />
    );
}
