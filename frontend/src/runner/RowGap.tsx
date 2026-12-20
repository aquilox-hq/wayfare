import {Show} from "solid-js";

/** The room of the rows a table does not draw, so that its scrollbar is that of them all. */
export function RowGap(props: {height: number}) {
    return (
        <Show when={props.height > 0}>
            {/* biome-ignore lint/a11y/noAriaHiddenOnFocusable: an empty row holds nothing that takes the focus */}
            <tr aria-hidden="true">
                <td colspan={5} style={{height: `${props.height}px`}}/>
            </tr>
        </Show>
    );
}
