import {Icon, IconName} from "../../icons/Icon";
import type {LoadingProps} from "./Loading.types";

/**
 * A view waiting on Go: a spinner and what is being loaded ("Loading history…").
 * Said by a screen reader as it appears.
 */
export function Loading(props: LoadingProps) {
    return (
        <p class={['flex items-center gap-2 type-small text-faint', props.class]} role="status">
            <Icon name={IconName.Spinner} size="sm" class="animate-spin motion-reduce:animate-none"/>
            {props.children}
        </p>
    );
}

/** What covers a preview until it has loaded: a spinner and what is being loaded, in the middle of a `relative` pane. */
export function LoadingCover(props: LoadingProps) {
    return (
        <div class={['absolute inset-0 flex items-center justify-center gap-2 bg-well text-faint', props.class]} role="status">
            <Icon name={IconName.Spinner} class="animate-spin motion-reduce:animate-none"/>
            {props.children}
        </div>
    );
}

/**
 * A line along the top of a pane while it waits, for work whose length is not
 * known, such as a send. Words beside it say the same, so it is hidden from
 * screen readers, and from reduced motion. It goes in a `relative` pane.
 */
export function LoadingBar() {
    return (
        <div class="pointer-events-none absolute inset-x-0 top-0 h-0.5 overflow-hidden motion-safe:animate-fade-late motion-reduce:hidden" aria-hidden="true">
            <div class="h-full w-1/3 bg-accent motion-safe:animate-progress"/>
        </div>
    );
}
