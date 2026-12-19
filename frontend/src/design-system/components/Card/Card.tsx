import {omit} from "solid-js";
import {Dynamic} from "@solidjs/web";
import type {CardProps} from "./Card.types";
import {edges, surfaces} from "./Card.styles";

/**
 * A box with `radius-md` on a ground, edged by a hairline unless `edge` is none:
 * a panel's body, a code box, a group of settings, a run's figures. Its padding
 * and layout go on `class`.
 */
export function Card(props: CardProps) {
    const rest = omit(props, 'as', 'surface', 'edge', 'class');
    return (
        <Dynamic
            component={props.as ?? 'div'}
            {...rest}
            class={[
                'rounded-md',
                edges[props.edge ?? 'soft'],
                surfaces[props.surface ?? 'surface'],
                props.class,
            ]}
        />
    );
}
