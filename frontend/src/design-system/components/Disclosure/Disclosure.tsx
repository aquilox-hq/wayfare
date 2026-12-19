import {omit} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import type {DisclosureProps} from "./Disclosure.types";

/**
 * The button that shows or hides a section below it: a caret that turns, then
 * its title, in the type of where it sits. Its width goes on `class`.
 */
export function Disclosure(props: DisclosureProps) {
    const rest = omit(props, 'open', 'controls', 'onToggle', 'class', 'children');
    return (
        <button
            type="button"
            {...rest}
            class={['focus-ring -ml-1 flex min-w-0 items-center gap-1 rounded-sm px-1 text-left', props.class]}
            aria-expanded={props.open ? 'true' : 'false'}
            aria-controls={props.controls}
            onClick={() => props.onToggle()}
        >
            <Icon name={IconName.CaretDown} size="xs" class={['text-faint motion-safe:transition-transform', {'-rotate-90': !props.open}]}/>
            {props.children}
        </button>
    );
}
