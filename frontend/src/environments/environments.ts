// The environments. Go keeps them on disk; this holds them for the screen.
import {createSignal} from "solid-js";
import {EnvironmentService} from "../../bindings/wayfare/internal/services/environments";
import {RequestService, type ScriptVariable, type ScriptVariables} from "../../bindings/wayfare/internal/services/requests";
import {Scope} from "../../bindings/wayfare/internal/core/script";
import type {Environment} from "../../bindings/wayfare/internal/store/environment";
import type {Format} from "../../bindings/wayfare/internal/formats/envtransfer";
import {changeSettings, settings} from "../settings/settings";
import {errorText} from "../lib/errors";

const NEW_NAME = 'New environment';

const [environments, show] = createSignal<Environment[]>([]);
const [environmentError, setError] = createSignal('');
/** Counts the saves that have reached disk, for what Go works out from them. */
const [environmentChanges, setChanges] = createSignal(0);
export {environments, environmentError, environmentChanges};

/** What scripts have set that no file holds: a collection's variables, and the global ones. */
const [scriptVariables, showScriptVariables] = createSignal<ScriptVariables>({collection: [], globals: []});
export {scriptVariables};

export async function loadScriptVariables(collection: string) {
    try {
        showScriptVariables(await RequestService.ScriptVariables(collection));
    } catch (error) {
        showError('Variables could not be loaded.')(error);
    }
}

// One save at a time, so that an earlier one cannot land after a later one.
let savingScript: Promise<unknown> = Promise.resolve();

/** Shows an edited set of variables at once, and keeps it for the scripts. */
export function saveScriptVariables(scope: Scope.ScopeCollection | Scope.ScopeGlobals, collection: string, edited: ScriptVariable[]) {
    showScriptVariables((all) => (scope === Scope.ScopeCollection ? {...all, collection: edited} : {...all, globals: edited}));
    savingScript = savingScript
        .then(() => RequestService.SetScriptVariables(scope, collection, edited))
        // what is on screen was not kept, so show what is held
        .catch((error) => loadScriptVariables(collection).then(() => showError('Could not save.')(error)));
}

/** Forgets a collection's variables set by scripts, or the global ones. */
export async function clearScriptVariables(scope: Scope.ScopeCollection | Scope.ScopeGlobals, collection: string) {
    try {
        await RequestService.ClearScriptVariables(scope, collection);
        await loadScriptVariables(collection);
    } catch (error) {
        showError('Could not clear the variables.')(error);
    }
}

/** The environment whose variables are filled in, if any. */
export const activeEnvironment = () => environments().find((e) => e.id === settings().environment);

/** The names that have a value just now. */
export const variableNames = () =>
    new Set((activeEnvironment()?.variables ?? []).filter((v) => !v.off && v.key.trim()).map((v) => v.key.trim()));

// shown in the Environments dialog, as environmentError; dialogs.ts's failed opens a notice instead
const showError = (what: string) => (error: unknown) => setError(`${what} ${errorText(error)}`);

export async function loadEnvironments() {
    try {
        const listing = await EnvironmentService.List();
        show(listing.environments ?? []);
        const problems = listing.problems ?? [];
        setError(problems.length ? `Could not read ${problems.join('; ')}` : '');
    } catch (error) {
        showError('Environments could not be loaded.')(error);
    }
}

/** Reads the environments again, after a script changed one on disk. */
export async function refreshEnvironments() {
    await loadEnvironments();
    setChanges((n) => n + 1);
}

// One save at a time, so that an earlier one cannot land after a later one.
let saving: Promise<unknown> = Promise.resolve();

/** Shows a change at once, and writes it. */
export function saveEnvironment(next: Environment) {
    show((list) => list.map((e) => (e.id === next.id ? next : e)));
    saving = saving.then(() => EnvironmentService.Save(next)).then(
        () => {
            setError('');
            setChanges((n) => n + 1);
        },
        // what is on screen was not kept, so show what is on disk
        (error) => loadEnvironments().then(() => showError('Could not save.')(error)),
    );
}

/** Makes an environment, under a name that is free, and returns its ID. */
export async function createEnvironment() {
    const taken = new Set(environments().map((e) => e.name.toLowerCase()));
    let name = NEW_NAME;
    for (let n = 2; taken.has(name.toLowerCase()); n++) name = `${NEW_NAME} ${n}`;
    try {
        const made = await EnvironmentService.Create(name);
        // the first one is put to use at once
        if (!activeEnvironment()) changeSettings({environment: made.id});
        await loadEnvironments();
        return made.id;
    } catch (error) {
        showError('Could not create an environment.')(error);
        return undefined;
    }
}

/** Saves a copy of an environment, and returns its ID. */
export async function duplicateEnvironment(id: string) {
    try {
        await saving; // so that the copy has what is on screen
        const copy = await EnvironmentService.Duplicate(id);
        await loadEnvironments();
        return copy.id;
    } catch (error) {
        showError('Could not duplicate.')(error);
        return undefined;
    }
}

export async function deleteEnvironment(id: string) {
    try {
        await saving;
        await EnvironmentService.Delete(id);
        if (settings().environment === id) changeSettings({environment: ''});
        await loadEnvironments();
        setChanges((n) => n + 1);
    } catch (error) {
        showError('Could not delete.')(error);
    }
}

/** What an import or export did; undefined if the user chose no file. Each of these throws if it failed. */
export type Transferred = {id: string; name: string; path: string};

/** Asks for a file in a format and adds what is in it as a new environment. */
export async function importEnvironmentFile(format: Format): Promise<Transferred | undefined> {
    const done = await EnvironmentService.ImportFile(format);
    if (!done.name) return undefined;
    await loadEnvironments();
    return done;
}

/** Adds the text of an environment in a format. `name` is for a format whose text has none. */
export async function importEnvironmentText(format: Format, text: string, name: string): Promise<Transferred> {
    const done = await EnvironmentService.ImportText(format, text, name);
    await loadEnvironments();
    return done;
}

export async function exportEnvironmentFile(id: string, format: Format): Promise<Transferred | undefined> {
    await saving; // so that the file has what is on screen
    const done = await EnvironmentService.ExportFile(id, format);
    return done.name ? done : undefined;
}

export async function exportEnvironmentText(id: string, format: Format): Promise<string> {
    await saving;
    return EnvironmentService.ExportText(id, format);
}
