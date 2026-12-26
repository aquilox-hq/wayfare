// What the app says about an update: beside the version in About, and before a
// restart that would lose something.
import {Obstacle} from "../../bindings/wayfare/internal/core/updates";
import {State, type Status} from "../../bindings/wayfare/internal/services/updates";
import {errorSentence} from "./errors";

/** What the button beside the version does. */
export enum UpdateAction {
    Check = 'check',
    Download = 'download',
    Cancel = 'cancel',
    Restart = 'restart',
    Releases = 'releases',
}

export type UpdateView = {
    /** How the update is. */
    text?: string;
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
    switch (status.state) {
        case State.Checking:
            return {button: {label: 'Checking…'}};
        case State.Latest:
            return {text: 'Wayfare is up to date.', button: check};
        case State.Available: {
            const text = `${status.version} is available.`;
            if (!status.obstacle) return {text, button: {label: 'Update', action: UpdateAction.Download}};
            return {
                text,
                ...byHand(status.obstacle, status.version),
                // a new download would not help a Mac app that only has to be moved
                button: status.obstacle === Obstacle.Translocated ? undefined : {label: 'Open Releases page', action: UpdateAction.Releases},
            };
        }
        case State.Downloading:
            return {text: `${status.percent}%`, button: {label: 'Cancel', action: UpdateAction.Cancel}};
        case State.Ready:
            return {button: {label: 'Restart to update', action: UpdateAction.Restart}};
        case State.CheckFailed:
            return {problem: `Update check failed. ${errorSentence(status.problem)}`, button: {label: 'Try again', action: UpdateAction.Check}};
        case State.DownloadFailed:
            return {problem: `Download failed. ${errorSentence(status.problem)}`, button: {label: 'Try again', action: UpdateAction.Download}};
        default:
            return {button: check};
    }
}

/** What a restart would lose, or '' if nothing. */
export function restartLoses(unsaved: number, running: boolean): string {
    const lost: string[] = [];
    if (unsaved === 1) lost.push('1 tab has unsaved changes. Restarting discards them.');
    if (unsaved > 1) lost.push(`${unsaved} tabs have unsaved changes. Restarting discards them.`);
    if (running) lost.push('A test run is in progress. Restarting stops it.');
    return lost.join(' ');
}
