import {omit} from "solid-js";
import type {ButtonProps} from "./Button.types";
import {variants, labels, sizes} from "./Button.styles";

export function Button(props: ButtonProps) {
    const rest = omit(props, 'variant', 'size', 'regular', 'class');
    return (
        <button
            type="button"
            {...rest}
            class={[
                'focus-ring inline-flex items-center justify-center gap-1',
                'disabled:cursor-not-allowed disabled:opacity-40',
                variants[props.variant ?? 'secondary'],
                props.regular ? 'type-small' : labels[props.variant ?? 'secondary'],
                props.variant === 'link' ? 'rounded-sm' : ['rounded-md border', sizes[props.size ?? 'md']],
                props.class,
            ]}
        />
    );
}
