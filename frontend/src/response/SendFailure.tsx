import {Show} from "solid-js";
import {FailureKind, type Failure} from "../../bindings/wayfare/internal/core/engine";
import {Button, Icon, IconName} from "../design-system";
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
        <div class="m-auto flex max-w-[380px] flex-col items-center gap-3 p-4 text-center" role="alert">
            <span class="flex size-10 flex-none items-center justify-center rounded-full bg-danger/15 text-danger">
                <Icon name={IconName.Warning} size="lg"/>
            </span>
            <div class="flex flex-col gap-1">
                <p class="type-body-strong">{props.failure.title}</p>
                <p class="break-words text-muted select-text" data-menu={Menu.Text}>{props.failure.message}</p>
            </div>
            <Show when={props.failure.detail}>
                <p class="max-w-full rounded-md border border-border bg-surface px-2.5 py-1.5 type-code-sm break-words text-muted select-text" data-menu={Menu.Text}>
                    {props.failure.detail}
                </p>
            </Show>
            <div class="flex flex-wrap justify-center gap-2">
                <Button size="sm" regular onClick={() => void send()}>Try again</Button>
                <Show when={remedies[props.failure.kind]}>
                    {(remedy) => <Button variant="outline" size="sm" regular onClick={() => remedy().open()}>{remedy().label}</Button>}
                </Show>
            </div>
            <Show when={props.failure.attempts > 1}>
                <p class="type-small text-faint">Tried {props.failure.attempts} times.</p>
            </Show>
        </div>
    );
}
