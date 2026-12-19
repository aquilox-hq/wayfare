import {Show} from "solid-js";
import {Button, Modal, ReadOnlyTable} from "../design-system";
import {Menu} from "../shell/menus";
import {clearCookies, removeCookie, storedCookies} from "../request/cookies";

/** The stored cookies that go with the active request, and what can be done with them. */
export function CookieDialog(props: {open: boolean; onClose: () => void}) {
    const cookies = () => storedCookies().cookies ?? [];

    return (
        <Modal title="Cookies" open={props.open} onClose={props.onClose}>
            <Show
                when={cookies().length}
                fallback={<p class="text-muted">No stored cookies are sent with this request.</p>}
            >
                <div class="flex flex-col gap-3">
                    <p class="type-small break-all text-muted">
                        Stored for <span class="type-code text-foreground select-text">{storedCookies().site}</span> and sent with this request.
                    </p>
                    <div class="max-h-[320px] overflow-auto">
                        <ReadOnlyTable
                            headings={['Name', 'Value']}
                            rows={cookies().map((c) => ({name: c.name, value: c.value}))}
                            menu={Menu.Text}
                            onRemove={(row) => void removeCookie(row.name)}
                        />
                    </div>
                    <div class="flex items-center justify-between gap-3">
                        <p class="type-small text-faint">Clear all removes every cookie for this domain.</p>
                        <Button variant="danger" size="sm" class="flex-none" onClick={() => void clearCookies()}>Clear all</Button>
                    </div>
                </div>
            </Show>
        </Modal>
    );
}
