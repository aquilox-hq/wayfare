import {Scope} from "../../bindings/wayfare/internal/core/script";
import {currentCollection} from "../collections/collections";
import {saveScriptVariables, scriptVariables} from "./environments";
import {Card, Icon, IconName, Text} from "../design-system";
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
            <Card edge="none" class="flex items-start gap-2 px-3 py-3">
                <Icon name={IconName.Info} size="sm" tone="info" class="mt-px"/>
                <Text as="p" variant="small" tone="faint" class="min-w-0 flex-1">
                    {collection()
                        ? <>For the collection “{currentCollection()}”, and what scripts set in <Text as="code" variant="code">{set()}</Text>.</>
                        : <>For every collection, and what scripts set in <Text as="code" variant="code">{set()}</Text>.</>}
                    {' '}Edit them here or in a script, and fill them into requests as <Text as="code" variant="code">{'{{name}}'}</Text>. Not saved: forgotten when the app closes.
                </Text>
            </Card>
        </div>
    );
}
