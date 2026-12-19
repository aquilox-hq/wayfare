import {omit} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import type {CheckboxProps} from "./Checkbox.types";

/** A native checkbox, drawn here because WebKit does not reliably apply accent-color. */
export function Checkbox(props: CheckboxProps) {
    const rest = omit(props, 'class');
    return (
        <span class={['relative inline-flex size-3.5 align-middle', props.class]}>
            <input
                {...rest}
                type="checkbox"
                class="focus-ring peer size-full cursor-pointer appearance-none rounded-sm border border-faint bg-transparent hover:border-muted checked:border-accent checked:bg-accent"
            />
            <Icon name={IconName.CheckBold} size="fill" class="pointer-events-none absolute inset-0 hidden text-accent-ink peer-checked:block"/>
        </span>
    );
}
