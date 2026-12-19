import {omit} from "solid-js";
import {Dynamic} from "@solidjs/web";
import type {BarProps} from "./Bar.types";
import {edges, surfaces} from "./Bar.styles";

/**
 * A strip of a pane ruled off by a hairline: a toolbar, a header or footer, a
 * sidebar's column. Its height, padding and layout go on `class`.
 */
export function Bar(props: BarProps) {
    const rest = omit(props, 'as', 'edge', 'surface', 'class');
    return (
        <Dynamic
            component={props.as ?? 'div'}
            {...rest}
            class={[edges[props.edge], props.surface ? surfaces[props.surface] : '', props.class]}
        />
    );
}
