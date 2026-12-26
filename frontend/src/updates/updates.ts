// Updates of the app. Go looks for them, downloads them and restarts into them;
// this holds how far that is, for the status bar and About. Imports store.ts and
// runner.ts, which never import this back.
import {Browser, Events} from "@wailsio/runtime";
import {createSignal} from "solid-js";
import {UpdatesStatus} from "../../bindings/events";
import {Obstacle} from "../../bindings/wayfare/internal/core/updates";
import {State, type Status, UpdateService} from "../../bindings/wayfare/internal/services/updates";
import {failed, openDialog} from "../dialogs/dialogs";
import {RELEASES} from "../lib/links";
import {looksForUpdates, restartLoses, UpdateAction} from "../lib/updates";
import {holdsWork, state} from "../request/store";
import {Phase, runners} from "../runner/runner";

export {Obstacle, State as UpdateState};

const [update, setUpdate] = createSignal<Status>({state: State.Idle, obstacle: Obstacle.$zero, version: '', percent: 0, problem: ''});
export {update};

/** Whether this copy of the app gets its updates from here. */
export const getsUpdates = () => looksForUpdates(update());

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
export const restartIntoUpdate = async () => { await UpdateService.Restart(); };

/** Restart, asking first if that would lose something. */
function askRestart() {
    const message = restartLoses(state.open.filter(holdsWork).length, runners.open.some((r) => r.phase === Phase.Running));
    if (message) openDialog({kind: 'restart', message});
    else restartIntoUpdate().catch(failed('Could not restart'));
}

const actions: Record<UpdateAction, () => void> = {
    [UpdateAction.Check]: () => void UpdateService.Check().catch(failed('Could not check for updates')),
    [UpdateAction.Download]: () => void UpdateService.Download().catch(failed('Could not download the update')),
    [UpdateAction.Cancel]: () => void UpdateService.Cancel().catch(failed('Could not cancel the download')),
    [UpdateAction.Restart]: askRestart,
    [UpdateAction.Releases]: () => void Browser.OpenURL(RELEASES).catch(failed('Could not open the page')),
};

export const runUpdateAction = (action: UpdateAction) => actions[action]();
