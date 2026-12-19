import {Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Button, Floating, Icon, IconName, Text} from "../design-system";
import {failed} from "../dialogs/dialogs";
import {formatSize} from "../lib/format";
import {MAX_SHOWN, MORE_TIMES, readOf, saveBody, type Pages} from "./bodies";

const SAVE_NAME = 'response';

/** Asks where to save the whole body, and writes it there; says so if it fails. */
export async function saveWholeBody(response: HttpResponse) {
    try {
        await saveBody(response, SAVE_NAME);
    } catch (error) {
        failed('Could not save the body')(error);
    }
}

/**
 * A badge floating over the foot of a body, centred that is shown only in part: how
 * much is shown, and a link for more. Load more reads one page from Go, the
 * first MORE_TIMES times; then Load all reads up to what an editor can take,
 * MAX_SHOWN, past which the rest can only be saved. Once all of it is shown,
 * the badge goes.
 */
export function BodyPages(props: {
    response: HttpResponse;
    /** What is read of the text shown, or undefined if only the response's own first page is. */
    pages: Pages | undefined;
    /** The size of the whole text shown: the body's, or its indented copy's. */
    size: number;
    onMore: (all: boolean) => void;
}) {
    const shown = () => props.pages?.next ?? props.response.shown;
    const more = () => shown() < props.size;
    const full = () => shown() >= MAX_SHOWN;
    const all = () => (props.pages?.loads ?? 0) >= MORE_TIMES;
    const state = () => readOf(props.response);

    return (
        <Show when={more() || props.response.stopped || state().error}>
            <Floating badge class="absolute bottom-1 left-1/2 flex max-w-11/12 min-w-72 -translate-x-1/2 items-center justify-between gap-8 whitespace-nowrap">
                <Show
                    when={state().error}
                    fallback={
                        <Text as="p" variant="small" tone="default" role="status" class="truncate">
                            <Show when={more()} fallback={<>Stopped at {formatSize(props.response.size)}: the rest was not read.</>}>
                                Showing {formatSize(shown())} of {formatSize(props.size)}.
                                <Show when={full()}> Save the body to read the rest.</Show>
                            </Show>
                        </Text>
                    }
                >
                    <Text as="p" variant="small" tone="danger" role="alert" class="truncate" title={state().error}>{state().error}</Text>
                </Show>
                <Show when={more() && !full() && props.response.bodyId}>
                    {/* a link, so that the badge is a line of text high */}
                    <Button variant="link" disabled={state().loading} onClick={() => props.onMore(all())}>
                        <Show when={state().loading} fallback={<Text variant="small">{all() ? 'Load all' : 'Load more'}</Text>}>
                            <Icon name={IconName.Spinner} size="sm" class="animate-spin motion-reduce:animate-none"/>
                            <Text variant="small">Loading…</Text>
                        </Show>
                    </Button>
                </Show>
            </Floating>
        </Show>
    );
}
