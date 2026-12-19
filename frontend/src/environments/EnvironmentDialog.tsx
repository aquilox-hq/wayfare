import {createEffect, createMemo, createSignal, For, Show} from "solid-js";
import {Button, EmptyState, ErrorText, Field, Icon, IconName, Input, Modal, panelId, Pill, StatusDot, tabKey} from "../design-system";
import {Scope} from "../../bindings/wayfare/internal/core/script";
import {currentCollection} from "../collections/collections";
import {
    createEnvironment, deleteEnvironment, clearScriptVariables, duplicateEnvironment, environmentError, environments, loadScriptVariables, saveEnvironment, scriptVariables,
} from "./environments";
import {environmentsAt} from "../dialogs/dialogs";
import {changeSettings, settings} from "../settings/settings";
import {EnvironmentTransfer} from "./EnvironmentTransfer";
import {Scripted, ScriptedVariables} from "./ScriptedVariables";
import {VariableTable} from "./VariableTable";

const TABS = 'environments';

/** One row of the list: a dot, the name, and a pill on the one in use. */
function Row(props: {id: string; label: string; selected: boolean; active?: boolean; onPick: (id: string) => void; onKey: (e: KeyboardEvent) => void}) {
    return (
        <button
            type="button"
            role="tab"
            class="focus-ring flex items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-muted aria-selected:bg-selected aria-selected:text-foreground"
            aria-selected={props.selected ? 'true' : 'false'}
            aria-controls={panelId(TABS, props.id)}
            tabindex={props.selected ? 0 : -1}
            onClick={() => props.onPick(props.id)}
            onKeyDown={props.onKey}
        >
            <StatusDot variant={props.active ? 'success' : 'muted'} dim={!props.active}/>
            <span class="min-w-0 flex-1 truncate">{props.label}</span>
            <Show when={props.active}>
                <Pill variant="success">Active</Pill>
            </Show>
        </button>
    );
}

export function EnvironmentDialog(props: {open: boolean; onClose: () => void}) {
    const [picked, setPicked] = createSignal('');
    // the one picked, or else the one in use, or else the first
    const scripted = createMemo(() => Object.values(Scripted).find((kind) => kind === picked()));
    const shown = createMemo(() =>
        environments().find((e) => e.id === picked()) ?? environments().find((e) => e.id === settings().environment) ?? environments()[0]);
    const selected = () => scripted() ?? shown()?.id ?? '';
    // every row of the list, in order, for the arrow keys
    const ids = () => [...environments().map((e) => e.id), Scripted.Collection, Scripted.Globals];
    const onKey = (e: KeyboardEvent) => {
        const next = tabKey(e, ids().indexOf(selected()), ids().length, true);
        if (next !== undefined) setPicked(ids()[next]);
    };

    // what scripts have set is read as the dialog opens: no script runs while it is open
    createEffect(
        () => [props.open, currentCollection()] as const,
        ([open, collection]) => { if (open) void loadScriptVariables(collection); },
    );
    // opened at a row of the list, or else at the environment in use
    createEffect(
        () => props.open,
        (open) => { if (open && environmentsAt()) setPicked(environmentsAt()); },
    );
    // the id of the environment asked about before it is deleted
    const [deleting, setDeleting] = createSignal('');

    const add = async () => {
        const id = await createEnvironment();
        if (id) setPicked(id);
    };
    const copy = async (id: string) => {
        const made = await duplicateEnvironment(id);
        if (made) setPicked(made);
    };
    // the page for import and export, which takes the place of the list and its panel
    const [transferring, setTransferring] = createSignal(false);
    // opens at the list, as the dialog does
    createEffect(
        () => props.open,
        (open) => { if (!open) setTransferring(false); },
    );

    return (
        <Modal title={transferring() ? 'Import or export environments' : 'Environments'} icon={IconName.Layers} size="lg" open={props.open} onClose={props.onClose}>
            <Show
                when={!transferring()}
                fallback={<EnvironmentTransfer id={selected()} onBack={() => setTransferring(false)} onImported={(added) => setPicked(added.id)}/>}
            >
                <div class="flex h-[480px]">
                    <div class="flex w-52 flex-none flex-col gap-1 overflow-auto border-r border-border p-2">
                        <div role="tablist" aria-label="Environments" aria-orientation="vertical" class="flex flex-col gap-1">
                            <For each={environments()} keyed={(e) => e.id}>
                                {(e) => <Row id={e().id} label={e().name} selected={selected() === e().id} active={e().id === settings().environment} onPick={setPicked} onKey={onKey}/>}
                            </For>
                            <button
                                type="button"
                                class="focus-ring flex items-center gap-2 rounded-md border border-dashed border-border px-2.5 py-1.5 text-left text-muted hover:text-foreground"
                                onClick={() => void add()}
                            >
                                <Icon name={IconName.Plus} size="sm"/>New environment
                            </button>
                            {/* what scripts set in memory, after the environments, which are files */}
                            <p class="mt-3 px-2.5 type-label text-faint">Other scopes</p>
                            <Row id={Scripted.Collection} label="Collection variables" selected={selected() === Scripted.Collection} onPick={setPicked} onKey={onKey}/>
                            <Row id={Scripted.Globals} label="Global variables" selected={selected() === Scripted.Globals} onPick={setPicked} onKey={onKey}/>
                        </div>
                        <Button size="sm" class="mt-auto flex-none" onClick={() => setTransferring(true)}><Icon name={IconName.Import} size="sm"/>Import / Export</Button>
                    </div>
                    <div class="flex min-w-0 flex-1 flex-col">
                        <div class="min-h-0 flex-1 overflow-auto p-4">
                            <Show when={environmentError()}>
                                <ErrorText class="pb-3">{environmentError()}</ErrorText>
                            </Show>
                            <Show when={scripted()} fallback={
                                <Show
                                    when={shown()}
                                    fallback={<EmptyState>No environments yet. Make one, then write a variable as <code class="type-code">{'{{name}}'}</code> in a request.</EmptyState>}
                                >
                                    {(environment) => (
                                        <div id={panelId(TABS, environment().id)} role="tabpanel" aria-label={environment().name} class="flex flex-col gap-3">
                                            <div class="flex items-end gap-2">
                                                <Field label="Name" class="min-w-0 flex-1">
                                                    <Input
                                                        value={environment().name}
                                                        onChange={(e) => {
                                                            const name = e.currentTarget.value.trim();
                                                            if (name) saveEnvironment({...environment(), name});
                                                            else e.currentTarget.value = environment().name;
                                                        }}
                                                    />
                                                </Field>
                                                <Show when={settings().environment !== environment().id}>
                                                    <Button class="flex-none" onClick={() => changeSettings({environment: environment().id})}>Make active</Button>
                                                </Show>
                                                <Button class="flex-none" onClick={() => void copy(environment().id)}>Duplicate</Button>
                                            </div>
                                            <VariableTable typed rows={environment().variables ?? []} onChange={(variables) => saveEnvironment({...environment(), variables})}/>
                                            <p class="type-small text-faint">
                                                Kept on this computer, outside your collections, as plain text. Secret values are hidden on screen and left out of an export.
                                            </p>
                                        </div>
                                    )}
                                </Show>
                            }>
                                {(kind) => <ScriptedVariables kind={kind()}/>}
                            </Show>
                        </div>
                        <Show when={scripted()}>
                            {(kind) => {
                                const collection = () => kind() === Scripted.Collection;
                                const held = () => (collection() ? scriptVariables().collection : scriptVariables().globals) ?? [];
                                return (
                                    <div class="flex flex-none items-center justify-end gap-2 border-t border-border px-4 py-1.5">
                                        <Button
                                            variant="danger"
                                            size="sm"
                                            disabled={!held().length}
                                            onClick={() => void clearScriptVariables(collection() ? Scope.ScopeCollection : Scope.ScopeGlobals, currentCollection())}
                                        >
                                            <Icon name={IconName.Trash} size="sm"/>Clear variables
                                        </Button>
                                    </div>
                                );
                            }}
                        </Show>
                        <Show when={!scripted() && shown()}>
                            {(environment) => (
                                <div class="flex flex-none items-center justify-end gap-2 border-t border-border px-4 py-1.5">
                                    <Show
                                        when={deleting() === environment().id}
                                        fallback={<Button variant="danger" size="sm" onClick={() => setDeleting(environment().id)}><Icon name={IconName.Trash} size="sm"/>Delete environment</Button>}
                                    >
                                        <p class="type-small text-muted">Delete “{environment().name}” and its variables?</p>
                                        <Button size="sm" onClick={() => setDeleting('')}>Cancel</Button>
                                        <Button variant="danger" size="sm" onClick={() => void deleteEnvironment(environment().id)}>Delete</Button>
                                    </Show>
                                </div>
                            )}
                        </Show>
                    </div>
                </div>
            </Show>
        </Modal>
    );
}
