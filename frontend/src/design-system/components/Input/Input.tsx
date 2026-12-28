import {omit} from "solid-js";
import type {InputProps, FieldProps} from "./Input.types";
import {control} from "./Input.styles";

/**
 * A text field. `cell` is one inside a table cell (Params, variables): no edge or
 * ground of its own, as the table draws them, and a row's height. `plain` holds
 * words rather than code, such as a description. `search` is the top bar's
 * search field: a row's height, sunk into the bar, in small muted type; its right
 * padding goes on `class`, to leave room for what sits at its end.
 */
export function Input(props: InputProps) {
    const rest = omit(props, 'class', 'cell', 'short', 'plain', 'search', 'iconRoom', 'seeThrough');
    if (props.search) {
        return (
            <input
                autocomplete="off"
                {...rest}
                class={['focus-field block h-row w-full rounded-md border border-border bg-field-soft type-small text-muted placeholder:text-muted', props.iconRoom ? 'pl-8' : 'pl-3', props.class]}
            />
        );
    }
    return (
        <input
            autocomplete="off"
            {...rest}
            class={[
                props.cell ? 'focus-field h-row w-full rounded-md px-2' : [control, props.short ? 'h-7' : 'min-h-9', 'border-border', {'bg-field': !props.seeThrough}],
                {'see-through': props.seeThrough},
                // plain: words, not code, such as a description, quieter than the values beside it
                props.plain ? 'type-body text-muted' : 'type-code',
                'placeholder:text-faint',
                props.class,
            ]}
        />
    );
}

/** A label above its control. */
export function Field(props: FieldProps) {
    return (
        // biome-ignore lint/a11y/noLabelWithoutControl: the control is in the children
        <label class={['flex flex-col gap-2 type-small text-muted', props.class]}>
            {props.label}
            {/* what is typed or picked is brighter than the label above it */}
            <span class="contents text-foreground">{props.children}</span>
        </label>
    );
}
