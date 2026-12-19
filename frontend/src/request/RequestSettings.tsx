import {For} from "solid-js";
import {Button, Divided, Pill, Text} from "../design-system";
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
            <Divided as="ul" class="flex-none">
                <For each={rows()} keyed={false}>
                    {(row) => (
                        <li class="px-1 py-3 first:pt-0">
                            <Text variant="small" class="flex items-center gap-2" as="div">
                                <Text as="p" variant="strong">{row().name}</Text>
                                <Button variant="link" aria-label={`Change ${row().name} in settings`} onClick={() => openSettings(row().id)}>
                                    Change
                                </Button>
                                <Pill variant={row().on ? 'success' : 'muted'} class="ml-auto min-w-9 justify-center">
                                    {row().value}
                                </Pill>
                            </Text>
                            <Text as="p" variant="small" tone="muted">{row().about}</Text>
                        </li>
                    )}
                </For>
            </Divided>
            <Text as="p" variant="small" tone="faint" class="px-1">These apply to every request.</Text>
        </>
    );
}
