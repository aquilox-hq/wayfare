import {createEffect, createMemo, createSignal, For, Show} from "solid-js";
import {Bar, Button, CodeEditor, EmptyState, ErrorText, Field, Hint, Icon, IconName, Input, ListRowButton, Modal, panelId, Pill, Separator, StatusDot, Switch, tabKey, Text} from "../design-system";
import {Scope} from "../../bindings/wayfare/internal/core/script";
import {currentCollection} from "../collections/collections";
import {
    createEnvironment, deleteEnvironment, clearScriptVariables, duplicateEnvironment, environmentError, environments, loadScriptVariables, saveEnvironment, scriptVariables,
} from "./environments";
import {environmentsAt} from "../dialogs/dialogs";
import {formatJson} from "../lib/json";
import {fromJson, SECRET_MARK, toJson} from "../lib/envJson";
import type {Environment, Variable} from "../../bindings/wayfare/internal/store/environment";
import {changeSettings, settings} from "../settings/settings";
import {Scripted, ScriptedVariables} from "./ScriptedVariables";
import {VariableTable} from "./VariableTable";

const TABS = 'environments';
const ADVANCED_ID = 'environment-advanced';

// underlines where the JSON breaks
const check = (text: string) => (text.trim() ? formatJson(text).problem : undefined);

/** One row of the list: a dot, the name, and a pill on the one in use. */
function Row(props: {id: string; label: string; selected: boolean; active?: boolean; onPick: (id: string) => void; onKey: (e: KeyboardEvent) => void}) {
    return (
        <ListRowButton
            size="item"
            mark="selected"
            role="tab"
            class="flex items-center gap-2"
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
        </ListRowButton>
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
    // opened at a row of the list, or else at the environment in use: the one last picked is not kept
    createEffect(
        () => props.open,
        (open) => { if (open) setPicked(environmentsAt()); },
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
    // the variables as JSON while they are edited as text, or null for the table
    const [json, setJson] = createSignal<string | null>(null);
    const [jsonError, setJsonError] = createSignal('');
    // a new document for each edit, so the editor starts from what is saved
    const [jsonKey, setJsonKey] = createSignal(0);
    createEffect(() => [props.open, selected()] as const, () => { setJson(null); setJsonError(''); setDeleting(''); });
    const editJson = (variables: Variable[]) => {
        setJsonKey((n) => n + 1);
        setJsonError('');
        setJson(toJson(variables));
    };
    const saveJson = (environment: Environment) => {
        const edited = fromJson(json() ?? '', environment.variables ?? []);
        if ('error' in edited) {
            setJsonError(edited.error);
            return;
        }
        saveEnvironment({...environment, variables: edited.variables});
        setJson(null);
    };

    return (
        <Modal title="Environments" icon={IconName.Layers} size="lg" sidebar open={props.open} onClose={props.onClose}>
                <div class="flex h-120">
                    <Bar edge="right" surface="surface" class="flex w-52 flex-none flex-col gap-1 overflow-auto p-2">
                        <div role="tablist" aria-label="Environments" aria-orientation="vertical" class="flex flex-col gap-1">
                            <For each={environments()} keyed={(e) => e.id}>
                                {(e) => <Row id={e().id} label={e().name} selected={selected() === e().id} active={e().id === settings().environment} onPick={setPicked} onKey={onKey}/>}
                            </For>
                            <ListRowButton size="add" class="flex items-center gap-2" onClick={() => void add()}>
                                <Icon name={IconName.Plus} size="sm"/>New environment
                            </ListRowButton>
                            {/* what scripts set in memory, after the environments, which are files */}
                            <Text as="p" variant="label" tone="faint" class="mt-3 px-3">Other scopes</Text>
                            <Row id={Scripted.Collection} label="Collection variables" selected={selected() === Scripted.Collection} onPick={setPicked} onKey={onKey}/>
                            <Row id={Scripted.Globals} label="Global variables" selected={selected() === Scripted.Globals} onPick={setPicked} onKey={onKey}/>
                        </div>
                    </Bar>
                    <Bar edge="none" surface="well-soft" class="flex min-w-0 flex-1 flex-col">
                        <div class="min-h-0 flex-1 overflow-auto p-4">
                            <Show when={environmentError()}>
                                <ErrorText class="pb-3">{environmentError()}</ErrorText>
                            </Show>
                            <Show when={scripted()} fallback={
                                <Show
                                    when={shown()}
                                    fallback={<EmptyState>No environments yet. Make one, then write a variable as <Text as="code" variant="code">{'{{name}}'}</Text> in a request.</EmptyState>}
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
                                                <Button class="flex-none" disabled={json() !== null} onClick={() => editJson(environment().variables ?? [])}>
                                                    <Icon name={IconName.Braces} size="sm"/>Edit JSON
                                                </Button>
                                            </div>
                                            <Show
                                                when={json() !== null}
                                                fallback={<VariableTable typed rows={environment().variables ?? []} onChange={(variables) => saveEnvironment({...environment(), variables})}/>}
                                            >
                                                <CodeEditor
                                                    label={`Variables of ${environment().name} as JSON`}
                                                    docKey={jsonKey()}
                                                    value={json() ?? ''}
                                                    language="json"
                                                    check={check}
                                                    class="h-64"
                                                    onChange={(text) => { setJson(text); setJsonError(''); }}
                                                />
                                                <Text as="p" variant="small" tone="faint">
                                                    Names and their values. A Secret value shows as {SECRET_MARK}: leave it as it is to keep it. Whether a variable is off or Secret stays as it was.
                                                </Text>
                                                <Show when={jsonError()}><ErrorText>{jsonError()}</ErrorText></Show>
                                            </Show>
                                            <section aria-labelledby={ADVANCED_ID} class="mt-3 flex flex-col gap-2">
                                                <Text as="h3" id={ADVANCED_ID} variant="label" tone="muted">Advanced</Text>
                                                <Separator/>
                                                <label class="flex items-center justify-between gap-4">
                                                    <span class="flex flex-col">
                                                        Protect this environment
                                                        <Text variant="small" tone="muted">Shows a red Send button and a red line under the title bar while this environment is in use. Requests are not blocked.</Text>
                                                    </span>
                                                    <Switch class="flex-none" checked={environment().protected} onChange={(e) => saveEnvironment({...environment(), protected: e.currentTarget.checked})}/>
                                                </label>
                                                <Separator/>
                                            </section>
                                            <Show when={environment().variables?.some((v) => v.locked)}>
                                                <ErrorText>A Secret value could not be decrypted on this computer. Type it again.</ErrorText>
                                            </Show>
                                            {/* while JSON is edited, its own note stands in */}
                                            <Show when={json() === null}>
                                                <Hint class="mt-3">
                                                    Secret values are encrypted on this computer and excluded from exports.
                                                </Hint>
                                            </Show>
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
                                    <Bar edge="top" class="flex flex-none items-center justify-end gap-2 px-4 py-2">
                                        <Button
                                            variant="danger"
                                            size="sm"
                                            disabled={!held().length}
                                            onClick={() => void clearScriptVariables(collection() ? Scope.ScopeCollection : Scope.ScopeGlobals, currentCollection())}
                                        >
                                            <Icon name={IconName.Trash} size="sm"/>Clear variables
                                        </Button>
                                    </Bar>
                                );
                            }}
                        </Show>
                        <Show when={!scripted() && shown()}>
                            {(environment) => (
                                <Bar edge="top" class="flex flex-none items-center justify-end gap-2 px-4 py-2">
                                    {/* while the variables are edited as JSON, the footer saves them */}
                                    <Show
                                        when={json() === null}
                                        fallback={
                                            <>
                                                <Button size="sm" onClick={() => setJson(null)}>Cancel</Button>
                                                <Button variant="primary" size="sm" onClick={() => saveJson(environment())}>Save</Button>
                                            </>
                                        }
                                    >
                                        <Button size="sm" class="mr-auto" onClick={() => void copy(environment().id)}>Duplicate</Button>
                                        <Show
                                            when={deleting() === environment().id}
                                            fallback={<Button variant="danger" size="sm" onClick={() => setDeleting(environment().id)}><Icon name={IconName.Trash} size="sm"/>Delete environment</Button>}
                                        >
                                            <Text as="p" variant="small" tone="muted">Delete “{environment().name}” and its variables?</Text>
                                            <Button size="sm" onClick={() => setDeleting('')}>Cancel</Button>
                                            <Button variant="danger" size="sm" onClick={() => void deleteEnvironment(environment().id)}>Delete</Button>
                                        </Show>
                                    </Show>
                                </Bar>
                            )}
                        </Show>
                    </Bar>
                </div>
        </Modal>
    );
}
