// Updates of the app. Go looks for them, downloads them and restarts into them;
// this holds how far that is, for the status bar and About.
import {Browser, Events} from "@wailsio/runtime";
import {createMemo, createRoot, createSignal} from "solid-js";
import {UpdatesStatus} from "../../bindings/events";
import {Obstacle} from "../../bindings/wayfare/internal/core/updates";
import {State, type Status, UpdateService} from "../../bindings/wayfare/internal/services/updates";
import {failed} from "../dialogs/dialogs";
import {RELEASES} from "../lib/links";
import {readNotes} from "../lib/releaseNotes";
import {holdsVersion, looksForUpdates, UpdateAction, updateView} from "../lib/updates";
import {type Channel, changeSettings} from "../settings/settings";
import {askLeave, letGo} from "../shell/leaving";

export {Obstacle, State as UpdateState};

const [update, setUpdate] = createSignal<Status>({state: State.Idle, obstacle: Obstacle.$zero, version: '', notes: '', published: 0, percent: 0, problem: ''});
export {update};

/** What the screen says of it. */
export const view = () => updateView(update());

/** The release notes of the new version. Read once for each, as the status changes with every percent. */
export const notes = createRoot(() => {
    const text = createMemo(() => update().notes);
    return createMemo(() => readNotes(text()));
});

/** The release notes of the version in use. */
export const currentNotes = readNotes(__RELEASE_NOTES__);

/** Whether this copy of the app gets its updates from here. */
export const getsUpdates = () => looksForUpdates(update());

/** Whether the channel must stay as it is, as a version of it is being installed. */
export const channelLocked = () => holdsVersion(update());

let pushed = false; // what was pushed is newer than an answer still on its way

Events.On(UpdatesStatus, (event) => {
    pushed = true;
    setUpdate(event.data);
});

/** Ask Go once how an update is; it pushes each change after that. */
export async function loadUpdates() {
    try {
        const status = await UpdateService.Status();
        if (!pushed) setUpdate(status);
    } catch (error) {
        failed('Could not read the update status')(error);
    }
}

/** Restart into the version that was downloaded. */
export const restartIntoUpdate = () => letGo(() => UpdateService.Restart());

const actions: Record<UpdateAction, () => Promise<unknown>> = {
    [UpdateAction.Check]: () => UpdateService.Check().catch(failed('Could not check for updates')),
    [UpdateAction.Download]: () => UpdateService.Download().catch(failed('Could not download the update')),
    [UpdateAction.Cancel]: () => UpdateService.Cancel().catch(failed('Could not cancel the download')),
    [UpdateAction.Restart]: () => askLeave('restart', restartIntoUpdate).catch(failed('Could not restart')),
    [UpdateAction.Releases]: () => Browser.OpenURL(RELEASES).catch(failed('Could not open the page')),
};

/** Ends when the work does; what goes wrong is shown, never thrown. */
export const runUpdateAction = (action: UpdateAction) => actions[action]();

/** Offer the versions of another channel, and look at once for what it has. */
export async function changeChannel(updateChannel: Channel) {
    // Go reads the channel from the saved settings
    if (await changeSettings({updateChannel})) void runUpdateAction(UpdateAction.Check);
}
