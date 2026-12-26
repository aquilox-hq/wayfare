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
    // About says why the app cannot do it itself, and what to do instead
    const start = () => (update().obstacle ? openAbout() : runUpdateAction(UpdateAction.Download));

    return (
        <Switch>
            <Match when={is(UpdateState.Available)}>
                <BarButton title="A new version is available" onClick={start}>Update to {update().version}</BarButton>
            </Match>
            <Match when={is(UpdateState.Downloading)}>
                <BarButton
                    class="flex items-center gap-2"
                    title="Cancel the download"
                    aria-label={`Downloading the update, ${update().percent}%. Cancel`}
                    onClick={() => runUpdateAction(UpdateAction.Cancel)}
                >
                    <DownloadBar/>
                    {update().percent}%
                </BarButton>
            </Match>
            <Match when={is(UpdateState.Ready)}>
                <BarButton title={`Install ${update().version}`} onClick={() => runUpdateAction(UpdateAction.Restart)}>Restart to update</BarButton>
            </Match>
            <Match when={is(UpdateState.DownloadFailed)}>
                <BarButton warning title="See why in About" onClick={openAbout}>Update failed</BarButton>
            </Match>
        </Switch>
    );
}
