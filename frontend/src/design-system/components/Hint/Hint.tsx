import {Icon, IconName} from "../../icons/Icon";
import type {HintProps} from "./Hint.types";

/** A note that explains what is around it: an info mark, and a sentence or two. */
export function Hint(props: HintProps) {
    return (
        <p class={['flex gap-1.5 type-small text-muted', props.class]}>
            {/* as tall as a line of the text, so that it sits beside the first one */}
            <span class="flex h-[1lh] flex-none items-center">
                <Icon name={IconName.Info} size="sm" class="text-info"/>
            </span>
            <span class="min-w-0">{props.children}</span>
        </p>
    );
}
