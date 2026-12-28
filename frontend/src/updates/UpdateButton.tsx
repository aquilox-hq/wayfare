import {Match, Switch} from "solid-js";
import {BarButton} from "../design-system";
import {openSettings, SettingId} from "../dialogs/dialogs";
import {UpdateAction} from "../lib/updates";
import {DownloadBar} from "./DownloadBar";
import {runUpdateAction, update, UpdateState} from "./updates";

/** The status bar's button for a new version. There is none until one is found. */
export function UpdateButton() {
    const is = (state: UpdateState) => update().state === state;
    const openAbout = () => openSettings(SettingId.Updates);

    return (
        <Switch>
            <Match when={is(UpdateState.Available)}>
                <BarButton accent title={`See ${update().version} in About`} onClick={openAbout}>Update Available</BarButton>
            </Match>
            <Match when={is(UpdateState.Downloading)}>
                <BarButton
                    class="flex items-center gap-2"
                    title="Cancel the download"
                    aria-label={`Downloading the update, ${update().percent}%. Cancel`}
                    onClick={() => void runUpdateAction(UpdateAction.Cancel)}
                >
                    <DownloadBar/>
                    {update().percent}%
                </BarButton>
            </Match>
            <Match when={is(UpdateState.Ready)}>
                <BarButton title={`Install ${update().version}`} onClick={() => void runUpdateAction(UpdateAction.Restart)}>Restart to update</BarButton>
            </Match>
            <Match when={is(UpdateState.DownloadFailed)}>
                <BarButton warning title="See why in About" onClick={openAbout}>Update failed</BarButton>
            </Match>
        </Switch>
    );
}
