// The command line tool, which Go installs and removes.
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
    AddingToPath = 'adding to path',
}

const [tool, setTool] = createSignal<Status | undefined>(undefined);
const [toolWork, setWork] = createSignal<ToolWork>(ToolWork.None);
const [toolError, setToolError] = createSignal('');
export {tool, toolWork, toolError, setToolError};

let working = false; // readable at once, unlike the signal

/** Ask Go how the tool is. During a change, its own answer says. */
export async function loadTool() {
    if (working) return;
    try {
        const status = await ExtensionService.Status();
        if (working) return;
        setTool(status);
        // what went wrong as the app started, when nobody was there to be told
        if (status.problem) setToolError(failedWith('Could not set up the command line tool.', status.problem));
    } catch (error) {
        setToolError(failedWith('Could not look for the command line tool.', error));
    }
}

async function change(work: ToolWork, call: () => Promise<Status>, failure: string) {
    if (working) return;
    working = true;
    setWork(work);
    setToolError('');
    try {
        setTool(await call());
    } catch (error) {
        setToolError(failedWith(failure, error));
    } finally {
        working = false;
        setWork(ToolWork.None);
    }
}

/** Install the app's own version, over an earlier one. */
export const installTool = () => change(ToolWork.Installing, ExtensionService.Install, 'Could not install the command line tool.');

export const removeTool = () => change(ToolWork.Removing, ExtensionService.Remove, 'Could not finish removing the command line tool.');

/** Make a terminal find the tool by its name. */
export const addToolToPath = () => change(ToolWork.AddingToPath, ExtensionService.AddToPath, 'Could not add the command line tool to your terminal.');
