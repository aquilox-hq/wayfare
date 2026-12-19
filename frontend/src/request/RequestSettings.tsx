import {For} from "solid-js";
import {Button} from "../design-system";
import {openSettings, SettingId} from "../dialogs/dialogs";
import {formatLimit} from "../lib/format";
import {settings} from "../settings/settings";

/**
 * The settings of the app that most change what a request gets back. Each is
 * changed in Settings.
 */
export function RequestSettings() {
    const rows = () => {
        const {followRedirects, timeout, verifyTls} = settings();
        return [
            {
                id: SettingId.FollowRedirects,
                name: 'Follow redirects',
                about: followRedirects ? 'A 3xx response is followed.' : 'A 3xx response is shown as it arrives.',
                on: followRedirects,
                value: followRedirects ? 'On' : 'Off',
            },
            {
                id: SettingId.Timeout,
                name: 'Timeout',
                about: timeout ? 'A send that takes longer is given up.' : 'A send is waited for until you cancel it.',
                on: timeout > 0,
                value: formatLimit(timeout),
            },
            {
                id: SettingId.VerifyTls,
                name: 'Verify TLS certificates',
                about: verifyTls ? 'A server with a certificate that cannot be trusted is refused.' : 'Any certificate is accepted.',
                on: verifyTls,
                value: verifyTls ? 'On' : 'Off',
            },
        ];
    };

    return (
        <>
            <ul class="flex-none divide-y divide-border">
                <For each={rows()} keyed={false}>
                    {(row) => (
                        <li class="px-1 py-3 first:pt-0">
                            <div class="flex items-center gap-2 type-small">
                                <p class="type-body-strong">{row().name}</p>
                                <Button variant="link" aria-label={`Change ${row().name} in settings`} onClick={() => openSettings(row().id)}>
                                    Change
                                </Button>
                                <span class={['ml-auto min-w-9 flex-none rounded-full whitespace-nowrap px-2 text-center type-small', row().on ? 'bg-success/20 text-success' : 'bg-selected text-muted']}>
                                    {row().value}
                                </span>
                            </div>
                            <p class="type-small text-muted">{row().about}</p>
                        </li>
                    )}
                </For>
            </ul>
            <p class="px-1 type-small text-faint">These apply to every request.</p>
        </>
    );
}
