import {Show} from "solid-js";
import {Button, Modal, ReadOnlyTable, Text} from "../design-system";
import {Menu} from "../shell/menus";
import {clearCookies, removeCookie, storedCookies} from "../request/cookies";

/** The stored cookies that go with the active request, and what can be done with them. */
export function CookieDialog(props: {open: boolean; onClose: () => void}) {
    const cookies = () => storedCookies().cookies ?? [];

    return (
        <Modal title="Cookies" open={props.open} onClose={props.onClose}>
            <Show
                when={cookies().length}
                fallback={<Text as="p" tone="muted">No stored cookies are sent with this request.</Text>}
            >
                <div class="flex flex-col gap-3">
                    <Text as="p" variant="small" tone="muted" class="break-all">
                        Stored for <Text variant="code" tone="default" select>{storedCookies().site}</Text> and sent with this request.
                    </Text>
                    <div class="max-h-[320px] overflow-auto">
                        <ReadOnlyTable
                            headings={['Name', 'Value']}
                            rows={cookies().map((c) => ({name: c.name, value: c.value}))}
                            menu={Menu.Text}
                            onRemove={(row) => void removeCookie(row.name)}
                        />
                    </div>
                    <div class="flex items-center justify-between gap-3">
                        <Text as="p" variant="small" tone="faint">Clear all removes every cookie for this domain.</Text>
                        <Button variant="danger" size="sm" class="flex-none" onClick={() => void clearCookies()}>Clear all</Button>
                    </div>
                </div>
            </Show>
        </Modal>
    );
}
