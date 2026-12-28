import {Match, Show, Switch} from "solid-js";
import {BarButton} from "../design-system";
import {openSettings, SettingId} from "../dialogs/dialogs";
import {DownloadBar} from "./DownloadBar";
import {update, UpdateState, view} from "./updates";

/** The status bar's button for a new version, once there is one: how far it is. It opens About, where the update is managed. */
export function UpdateButton() {
    const is = (state: UpdateState) => update().state === state;
    const failed = () => is(UpdateState.DownloadFailed);

    return (
        <Show when={view().news}>
            <BarButton
                class="flex items-center gap-2"
                accent={is(UpdateState.Available) || is(UpdateState.Ready)}
                warning={failed()}
                title="Open About"
                aria-label={is(UpdateState.Downloading) ? `Downloading the update, ${update().percent}%` : undefined}
                onClick={() => openSettings(SettingId.Updates)}
            >
                <Switch fallback="Update Available">
                    <Match when={is(UpdateState.Downloading)}><DownloadBar/>{update().percent}%</Match>
                    <Match when={is(UpdateState.Ready)}>Update Ready</Match>
                    <Match when={failed()}>Update Failed</Match>
                </Switch>
            </BarButton>
        </Show>
    );
}
