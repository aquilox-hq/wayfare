import {omit} from "solid-js";
import type {ListRowButtonProps} from "./ListRow.types";
import {listRow} from "./ListRow";

/**
 * A list row that is a <button>: the `listRow` look on a native button. Its
 * layout (flex, gap, padding for a nested row) goes on `class`; `role`, `aria-*`
 * and the handlers pass through, so a row can also be a tab.
 */
export function ListRowButton(props: ListRowButtonProps) {
    const rest = omit(props, 'size', 'mark', 'class');
    return <button type="button" {...rest} class={[listRow(props.size, props.mark), props.class]}/>;
}
