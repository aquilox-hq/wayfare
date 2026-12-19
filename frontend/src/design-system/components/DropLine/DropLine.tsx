import type {DropLineProps} from "./DropLine.types";

/**
 * Where a row being dragged will land: an accent line across the list, `top`
 * pixels down the positioned box it is in, worked out as the pointer moves.
 */
export function DropLine(props: DropLineProps) {
    return (
        <div
            class="pointer-events-none absolute right-2 left-2 h-0.5 -translate-y-px rounded-full bg-accent"
            style={{top: `${props.top}px`}}
            aria-hidden="true"
        />
    );
}
