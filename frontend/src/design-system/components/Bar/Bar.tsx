import {omit} from "solid-js";
import {Dynamic} from "@solidjs/web";
import type {BarProps} from "./Bar.types";
import {alertLine, edges, softEdges, surfaces} from "./Bar.styles";

/**
 * A strip of a pane ruled off by a hairline: a toolbar, a header or footer, a
 * sidebar's column. Its height, padding and layout go on `class`.
 */
export function Bar(props: BarProps) {
    const rest = omit(props, 'as', 'edge', 'soft', 'surface', 'alert', 'class');
    return (
        <Dynamic
            component={props.as ?? 'div'}
            {...rest}
            class={[(props.soft ? softEdges : edges)[props.edge], props.surface ? surfaces[props.surface] : '', props.alert ? alertLine : '', props.class]}
        />
    );
}
