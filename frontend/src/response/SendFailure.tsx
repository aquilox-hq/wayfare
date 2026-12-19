import {Show} from "solid-js";
import {FailureKind, type Failure} from "../../bindings/wayfare/internal/core/engine";
import {Button, Card, Icon, IconBadge, IconName, Text} from "../design-system";
import {openEnvironments, openSettings, SettingId} from "../dialogs/dialogs";
import {Menu} from "../shell/menus";
import {send} from "../request/store";

// What bears on a way of failing, for those that have something.
const remedies: Partial<Record<FailureKind, {label: string; open: () => void}>> = {
    [FailureKind.FailureTimeout]: {label: 'Change timeout', open: () => openSettings(SettingId.Timeout)},
    [FailureKind.FailureCertificate]: {label: 'TLS settings', open: () => openSettings(SettingId.VerifyTls)},
    [FailureKind.FailureVariable]: {label: 'Environments', open: openEnvironments},
};

/** Why a send brought no response, and what can be done about it. */
export function SendFailure(props: {failure: Failure}) {
    return (
        <div class="m-auto flex max-w-95 flex-col items-center gap-3 p-4 text-center" role="alert">
            <IconBadge tone="danger" size="lg" round>
                <Icon name={IconName.Warning} size="lg"/>
            </IconBadge>
            <div class="flex flex-col gap-1">
                <Text as="p" variant="strong">{props.failure.title}</Text>
                <Text as="p" tone="muted" select class="break-words" data-menu={Menu.Text}>{props.failure.message}</Text>
            </div>
            <Show when={props.failure.detail}>
                <Card as="p" class="max-w-full px-3 py-2 break-words">
                    <Text variant="code-sm" tone="muted" select data-menu={Menu.Text}>{props.failure.detail}</Text>
                </Card>
            </Show>
            <div class="flex flex-wrap justify-center gap-2">
                <Button size="sm" regular onClick={() => void send()}>Try again</Button>
                <Show when={remedies[props.failure.kind]}>
                    {(remedy) => <Button variant="outline" size="sm" regular onClick={() => remedy().open()}>{remedy().label}</Button>}
                </Show>
            </div>
            <Show when={props.failure.attempts > 1}>
                <Text as="p" variant="small" tone="faint">Tried {props.failure.attempts} times.</Text>
            </Show>
        </div>
    );
}
