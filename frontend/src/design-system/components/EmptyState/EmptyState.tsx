import type {EmptyStateProps} from "./EmptyState.types";

/**
 * What a list or table says when it has nothing to show: "No runs yet. A run is
 * kept here when it ends." Tell the user what will fill it, or what to do.
 */
export function EmptyState(props: EmptyStateProps) {
    return <p class={['text-muted', props.class]}>{props.children}</p>;
}
