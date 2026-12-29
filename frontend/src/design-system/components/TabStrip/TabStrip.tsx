import {omit} from "solid-js";
import type {JSX} from "@solidjs/web";
import type {StripMark, StripButtonProps} from "./TabStrip.types";
import {borderOfMethod} from "./TabStrip.styles";

/**
 * The look of a tab in the tab strip, a class as the tab holds its own behaviour:
 * a hairline after it, and along its top a 2px line, in the colour of its `mark`
 * while it is shown. A dragged tab passes over the others: above them, raised on
 * a lighter ground so their names do not show through it, and edged all round.
 * Its left edge takes the place of the line before it (-ml-px), so no tab moves
 * by its width.
 */
export function stripTab(mark: StripMark, shown: boolean, dragging: boolean): JSX.HTMLAttributes<HTMLElement>['class'] {
    return [
        'group relative flex max-w-49 flex-none border-t-2 border-r border-r-border',
        shown ? (mark === 'runner' ? 'border-t-accent' : borderOfMethod(mark)) : dragging ? 'border-t-border' : 'border-t-transparent',
        dragging ? '-ml-px border-l border-l-border z-raised bg-raised' : {'bg-pane': shown},
    ];
}

/**
 * A button at an end of the tab strip, its full height, such as New tab or Save,
 * with a hairline on its left, or on `both` sides (`edge`). With both, the left one
 * lies over the last tab's own, so it is there too when that tab is cut off, and
 * never doubled. `ready` is a button with
 * something to act on, such as Save with unsaved changes: raised, in the main
 * colour; otherwise it is muted. Its width goes on `class`.
 */
export function StripButton(props: StripButtonProps) {
    const rest = omit(props, 'edge', 'ready', 'class');
    return (
        <button
            type="button"
            {...rest}
            class={[
                'focus-ring flex flex-none items-center justify-center gap-1 type-body-strong',
                props.edge === 'both' ? 'relative -ml-px border-x border-border' : 'border-l border-border',
                props.ready ? 'bg-raised text-foreground hover:bg-selected' : 'text-muted hover:bg-selected hover:text-foreground',
                props.class,
            ]}
        />
    );
}
