// The command line tool, which Go installs and removes. Its state is kept here,
// not in the dialog, so that a download goes on when Settings is closed.
import {CancelError, type CancellablePromise} from "@wailsio/runtime";
import {createSignal} from "solid-js";
import {ExtensionService} from "../../bindings/wayfare/internal/services/extensions";
import type {Status} from "../../bindings/wayfare/internal/services/extensions";
import {failedWith} from "../lib/errors";

export {State as ToolState} from "../../bindings/wayfare/internal/services/extensions";

/** What is being done with the tool. */
export enum ToolWork {
    None = 'none',
    Installing = 'installing',
    Removing = 'removing',
    /** Deleting a file in its place, which is not the tool. */
    Deleting = 'deleting',
}

const [tool, setTool] = createSignal<Status | undefined>(undefined);
const [toolWork, setWork] = createSignal<ToolWork>(ToolWork.None);
const [toolError, setToolError] = createSignal('');
export {tool, toolWork, toolError, setToolError};

let working = false; // readable at once, unlike the signal
let download: CancellablePromise<Status> | undefined;

/** Ask Go how the tool is. During a change, its own answer says. */
export async function loadTool() {
    if (working) return;
    try {
        const status = await ExtensionService.Status();
        if (!working) setTool(status);
    } catch (error) {
        setToolError(failedWith('Could not look for the command line tool.', error));
    }
}

async function change(work: ToolWork, call: CancellablePromise<Status>, failure: string) {
    working = true;
    setWork(work);
    setToolError('');
    try {
        setTool(await call);
    } catch (error) {
        if (!(error instanceof CancelError)) setToolError(failedWith(failure, error));
    } finally {
        working = false;
        setWork(ToolWork.None);
    }
    // a cancel can come too late to stop it, so what is there is asked again
    await loadTool();
}

/** Download and install the app's own version, over an earlier one. */
export async function installTool() {
    if (working) return;
    download = ExtensionService.Install();
    await change(ToolWork.Installing, download, 'Could not finish installing the command line tool.');
}

/** Install the tool where there is a file of the user's, which keeps its content under the status's `backup` name. */
export async function replaceTool() {
    if (working) return;
    download = ExtensionService.Replace();
    await change(ToolWork.Installing, download, 'Could not finish replacing the file with the command line tool.');
}

/** Delete the file of the user's that is in the tool's place, for good. */
export async function deleteFileInPlace() {
    if (working) return;
    await change(ToolWork.Deleting, ExtensionService.DeleteForeign(), 'Could not delete the file.');
}

/** Stop a download; what was installed before stays. */
export const cancelInstall = () => void download?.cancel();

export async function removeTool() {
    if (working) return;
    await change(ToolWork.Removing, ExtensionService.Remove(), 'Could not finish uninstalling the command line tool.');
}
