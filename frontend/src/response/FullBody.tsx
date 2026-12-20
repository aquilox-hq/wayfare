import {Show} from "solid-js";
import {Bar, Modal, Text} from "../design-system";
import {formatSize} from "../lib/format";
import {BodyPanel} from "./BodyPanel";
import type {BodyState} from "./bodyState";
import {mediaType} from "./bodyView";

/** The body over the whole window, with room to look through it. */
export function FullBody(props: {body: BodyState; open: boolean; onClose: () => void}) {
    return (
        <Modal title="Response body" size="full" open={props.open} onClose={props.onClose}>
            {/* built only while open, so a large body is not drawn twice until then */}
            <Show when={props.open}>
                <Bar edge="none" surface="well" class="flex min-h-0 flex-1 flex-col">
                    <BodyPanel
                        full
                        body={props.body}
                        lead={
                            <Text as="p" variant="code-sm" tone="muted" select class="min-w-0 truncate">
                                {mediaType(props.body.response())} · {formatSize(props.body.response().size)}
                                <Show when={props.body.shown().partial}><Text tone="warning"> · only the start is shown</Text></Show>
                            </Text>
                        }
                    />
                </Bar>
            </Show>
        </Modal>
    );
}
