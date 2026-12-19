import {omit} from "solid-js";
import type {SwitchProps} from "./Switch.types";

/**
 * An on/off setting that takes effect at once. A native checkbox with the switch
 * role, so Space, labels and screen readers work as they do for a checkbox.
 */
export function Switch(props: SwitchProps) {
    const rest = omit(props, 'class');
    return (
        <span class={['relative inline-flex h-5 w-9', props.class]}>
            <input
                {...rest}
                type="checkbox"
                // biome-ignore lint/a11y/useAriaPropsForRole: a checkbox gives its checked state to role="switch"; aria-checked would repeat it
                role="switch"
                class="focus-ring peer size-full cursor-pointer appearance-none rounded-full border border-faint bg-transparent hover:border-muted checked:border-accent checked:bg-accent"
            />
            {/* the thumb: its place says on or off, not the colour alone */}
            <span class="pointer-events-none absolute top-1 left-1 size-3 rounded-full bg-muted transition-transform peer-checked:translate-x-4 peer-checked:bg-accent-ink motion-reduce:transition-none" aria-hidden="true"/>
        </span>
    );
}
