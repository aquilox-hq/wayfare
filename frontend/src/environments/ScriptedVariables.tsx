import {Scope} from "../../bindings/wayfare/internal/core/script";
import {currentCollection} from "../collections/collections";
import {saveScriptVariables, scriptVariables} from "./environments";
import {Icon, IconName} from "../design-system";
import {VariableTable} from "./VariableTable";

/** Which of the two sets that scripts keep in memory. */
export enum Scripted {
    Collection = 'scripts:collection',
    Globals = 'scripts:globals',
}

/** The variables that scripts keep in memory, not in a file: edited here, or cleared. */
export function ScriptedVariables(props: {kind: Scripted}) {
    const collection = () => props.kind === Scripted.Collection;
    const scope = () => (collection() ? Scope.ScopeCollection : Scope.ScopeGlobals);
    const variables = () => (collection() ? scriptVariables().collection : scriptVariables().globals) ?? [];
    const set = () => (collection() ? 'wa.collectionVariables' : 'wa.globals');

    return (
        <div class="flex flex-col gap-3" role="tabpanel" aria-label={collection() ? 'Collection variables' : 'Global variables'}>
            <VariableTable
                rows={variables().map((v) => ({key: v.name, value: v.value, off: false, secret: false}))}
                onChange={(rows) => saveScriptVariables(scope(), currentCollection(), rows.map((r) => ({name: r.key, value: r.value})))}
            />
            <div class="flex items-start gap-2 rounded-md bg-surface/70 px-3 py-2.5">
                <Icon name={IconName.Info} size="sm" class="mt-px text-info"/>
                <p class="min-w-0 flex-1 type-small text-faint">
                    {collection()
                        ? <>For the collection “{currentCollection()}”, and what scripts set in <code class="type-code">{set()}</code>.</>
                        : <>For every collection, and what scripts set in <code class="type-code">{set()}</code>.</>}
                    {' '}Edit them here or in a script, and fill them into requests as <code class="type-code">{'{{name}}'}</code>. Not saved: forgotten when the app closes.
                </p>
            </div>
        </div>
    );
}
