import {Show} from "solid-js";
import {Icon} from "../../icons/Icon";
import {Text} from "../../primitives/Text";
import {IconBadge} from "../IconBadge";
import type {SpotlightProps} from "./Spotlight.types";

/**
 * Good news, which stands out from everything around it: a glow of the accent, with
 * an icon on the accent itself. For one thing at a time, such as a new version of the app.
 */
export function Spotlight(props: SpotlightProps) {
    return (
        <div class={['spotlight flex items-center gap-3', props.band ? 'border-b p-4' : 'rounded-md border p-3']}>
            <IconBadge tone="accent" size="lg"><Icon name={props.icon} size="lg"/></IconBadge>
            <div class="flex min-w-0 flex-1 flex-col">
                <Text variant="subtitle">{props.title}</Text>
                {props.about}
            </div>
            <Show when={props.children}><div class="flex flex-none items-center gap-2">{props.children}</div></Show>
        </div>
    );
}
