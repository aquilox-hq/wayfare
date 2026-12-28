// What About says of an update.
import {Obstacle} from "../../bindings/wayfare/internal/core/updates";
import {State, type Status} from "../../bindings/wayfare/internal/services/updates";
import {errorSentence} from "./errors";

/** What the button beside it does. */
export enum UpdateAction {
    Check = 'check',
    Download = 'download',
    Cancel = 'cancel',
    Restart = 'restart',
    Releases = 'releases',
}

export type UpdateView = {
    /** There is a new version, so it stands out. */
    news?: boolean;
    /** How the update is. */
    text?: string;
    /** What to know of it, in a line. */
    about?: string;
    /** What went wrong. */
    problem?: string;
    /** Why the app cannot update itself, and what to do instead; `command` is to run in a terminal. */
    note?: string;
    command?: string;
    /** The button, if there is something to do. While it checks, it has a label but no action. */
    button?: {label: string; action?: UpdateAction};
};

/** Whether this copy of the app ever looks for updates by itself. */
export const looksForUpdates = (status: Status) => status.obstacle !== Obstacle.NotRelease && status.obstacle !== Obstacle.Flatpak;

/** Whether a version is being downloaded or waits for a restart, so that no other can be looked for. */
export const holdsVersion = (status: Status) => status.state === State.Downloading || status.state === State.Ready;

/** Why the app cannot replace itself with a version, and how to install it by hand. */
function byHand(obstacle: Obstacle, version: string): Pick<UpdateView, 'note' | 'command'> {
    const system = (kind: string) => `Installed as a system package. Download the ${kind} file, then run:`;
    switch (obstacle) {
        case Obstacle.Deb:
            return {note: system('.deb'), command: `sudo apt install ./wayfare-v${version}-linux-amd64.deb`};
        case Obstacle.RPM:
            return {note: system('.rpm'), command: `sudo dnf install ./wayfare-v${version}-linux-x86_64.rpm`};
        case Obstacle.Translocated:
            return {note: 'To install updates, move Wayfare to the Applications folder and reopen it.'};
        default:
            return {note: 'Wayfare cannot write to its folder. Download and replace the app manually.'};
    }
}

export function updateView(status: Status): UpdateView {
    if (status.obstacle === Obstacle.NotRelease) return {note: 'Updates are unavailable in this build.'};
    if (status.obstacle === Obstacle.Flatpak) return {note: 'Updates are managed by Flatpak.'};

    const check = {label: 'Check for updates', action: UpdateAction.Check};
    const here = `Wayfare ${status.version} is here`;
    switch (status.state) {
        case State.Checking:
            return {text: 'Checking for updates…', button: {label: check.label}};
        case State.Latest:
            return {text: 'Wayfare is up to date.', button: check};
        case State.Available:
            if (!status.obstacle) return {news: true, text: here, button: {label: 'Update', action: UpdateAction.Download}};
            return {
                news: true,
                text: here,
                ...byHand(status.obstacle, status.version),
                // a new download would not help a Mac app that only has to be moved
                button: status.obstacle === Obstacle.Translocated ? undefined : {label: 'Releases page', action: UpdateAction.Releases},
            };
        case State.Downloading:
            return {news: true, text: here, button: {label: 'Cancel', action: UpdateAction.Cancel}};
        case State.Ready:
            return {news: true, text: `Wayfare ${status.version} is ready`, about: 'Restart to start using it.', button: {label: 'Restart', action: UpdateAction.Restart}};
        case State.CheckFailed:
            return {problem: `Update check failed. ${errorSentence(status.problem)}`, button: {label: 'Try again', action: UpdateAction.Check}};
        case State.DownloadFailed:
            return {news: true, text: here, problem: `Download failed. ${errorSentence(status.problem)}`, button: {label: 'Try again', action: UpdateAction.Download}};
        default:
            return {text: 'Updates', button: check};
    }
}
