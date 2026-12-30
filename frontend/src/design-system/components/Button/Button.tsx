import {omit, Show} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import type {ButtonProps} from "./Button.types";
import {variants, labels, sizes} from "./Button.styles";

export function Button(props: ButtonProps) {
    const isLink = () => props.variant === 'link' || props.variant === 'quietLink';
    const rest = omit(props, 'variant', 'size', 'regular', 'external', 'class', 'children');
    return (
        <button
            type="button"
            {...rest}
            class={[
                'focus-ring inline-flex items-center justify-center gap-1',
                'disabled:cursor-not-allowed disabled:opacity-40',
                variants[props.variant ?? 'secondary'],
                props.regular ? 'type-small' : labels[props.variant ?? 'secondary'],
                isLink() ? 'rounded-sm' : ['rounded-md border', sizes[props.size ?? 'md']],
                props.class,
            ]}
        >
            <Show when={props.external} fallback={props.children}>
                <span class="min-w-0 truncate">{props.children}</span>
                <Icon name={IconName.ArrowOut} size="sm"/>
            </Show>
        </button>
    );
}
