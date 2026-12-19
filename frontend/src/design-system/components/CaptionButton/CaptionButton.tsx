import {omit} from "solid-js";
import type {CaptionButtonProps} from "./CaptionButton.types";

/**
 * Minimise, maximise or close, at the end of the top bar on Windows and Linux,
 * where the window has no frame of its own. 46px wide, as Windows' own caption
 * buttons are (DESIGN.md, Layout), and as tall as the bar. `close` turns `danger`
 * under the pointer. The icon is its child.
 */
export function CaptionButton(props: CaptionButtonProps) {
    const rest = omit(props, 'close', 'class');
    return (
        <button
            type="button"
            {...rest}
            class={[
                'focus-ring flex h-full w-[46px] items-center justify-center text-muted',
                props.close ? 'hover:bg-danger hover:text-ground' : 'hover:bg-selected hover:text-foreground',
                props.class,
            ]}
        />
    );
}
