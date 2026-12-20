import {Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Button, Floating, Icon, IconName, Text} from "../design-system";
import {failed} from "../dialogs/dialogs";
import {formatSize} from "../lib/format";
import {readAll, readOf, saveBody} from "./bodies";
import {LIMIT, type Source} from "./bodyView";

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
 * A badge over the foot of a body that is read from Go: while the rest of it is
 * read, how much; if that failed, why, with Try again; and once read, if it is
 * past what the screen holds (LIMIT), how much is shown, or if the download
 * stopped, where. A body shown whole has no badge.
 */
export function BodyPages(props: {response: HttpResponse; source: Source}) {
    const read = () => readOf(props.response);
    const pages = () => read()[props.source];
    // the indented copy's size is known once it is made; till then, the body's
    const size = () => pages()?.size ?? props.response.size;
    const loading = () => read().loading === props.source;
    const shown = () => pages()?.next ?? 0;
    const cut = () => !!pages() && shown() < size();
    const error = () => (loading() ? undefined : read().errors?.[props.source]);

    return (
        <Show when={loading() || error() || cut() || props.response.stopped}>
            <Floating badge class="absolute bottom-1 left-1/2 flex max-w-11/12 min-w-72 -translate-x-1/2 items-center justify-between gap-8 whitespace-nowrap">
                <Show
                    when={error()}
                    fallback={
                        <Text as="p" variant="small" tone="default" role="status" class="flex items-center gap-2 truncate">
                            <Show
                                when={loading()}
                                fallback={
                                    <Show when={cut()} fallback={<>Stopped at {formatSize(props.response.size)}: the rest was not read.</>}>
                                        Showing {formatSize(shown())} of {formatSize(size())}. Save the body to read the rest.
                                    </Show>
                                }
                            >
                                <Icon name={IconName.Spinner} size="sm" class="flex-none animate-spin motion-reduce:animate-none"/>
                                Loading {formatSize(Math.min(size(), LIMIT[props.source]))} of {formatSize(size())}…
                            </Show>
                        </Text>
                    }
                >
                    <Text as="p" variant="small" tone="danger" role="alert" class="truncate" title={error()}>{error()}</Text>
                    {/* a link, so that the badge is a line of text high */}
                    <Button variant="link" onClick={() => void readAll(props.response, props.source)}>
                        <Text variant="small">Try again</Text>
                    </Button>
                </Show>
            </Floating>
        </Show>
    );
}
