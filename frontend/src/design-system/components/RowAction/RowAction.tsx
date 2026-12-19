import {omit} from "solid-js";
import {Icon} from "../../icons/Icon";
import type {RowActionProps} from "./RowAction.types";

/** A small icon button that acts on its row: remove a header, close a tab, open a folder's menu. */
export function RowAction(props: RowActionProps) {
    const rest = omit(props, 'icon', 'label', 'reveal', 'pressed', 'title', 'class');
    return (
        <button
            type="button"
            {...rest}
            aria-label={props.label}
            aria-pressed={props.pressed === undefined ? undefined : props.pressed ? 'true' : 'false'}
            title={props.title ?? props.label}
            class={[
                'focus-ring flex size-5 flex-none items-center justify-center rounded-sm hover:bg-selected hover:text-foreground',
                props.pressed ? 'text-accent' : 'text-faint',
                {'opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 focus-visible:opacity-100': (props.reveal ?? 'hover') === 'hover'},
                props.class,
            ]}
        >
            <Icon name={props.icon} size="sm"/>
        </button>
    );
}
