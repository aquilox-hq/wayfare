import {Show} from "solid-js";
import {Dynamic} from "@solidjs/web";
import {Text} from "../../primitives/Text";
import {Card} from "../Card";
import type {ActionListProps, ActionRowProps} from "./ActionRow.types";
import {list, row} from "./ActionRow.styles";

/**
 * A thing and what can be done with it: its title, a line about it, and its
 * actions at the right, which are `sm` `outline` buttons or one control. A
 * setting, a server that agents may send to, a change to undo.
 */
export function ActionRow(props: ActionRowProps) {
    return (
        <Dynamic component={props.as ?? 'div'} class={row}>
            <span class="flex min-w-0 flex-1 items-center gap-3">
                {props.lead}
                <span class="flex min-w-0 flex-1 flex-col">
                    {props.title}
                    <Show when={props.about}><Text variant="small" tone="muted" class="min-w-0">{props.about}</Text></Show>
                </span>
            </span>
            <Show when={props.children}><span class="flex flex-none items-center gap-2">{props.children}</span></Show>
        </Dynamic>
    );
}

/** Action rows in a box, each an `li`, with a hairline between them. */
export function ActionList(props: ActionListProps) {
    return <Card as="ul" aria-label={props.label} class={list}>{props.children}</Card>;
}
