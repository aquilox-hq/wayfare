import {createSignal, Match, Show, Switch} from "solid-js";
import {Bar, Breadcrumb, Button, Icon, IconName, Separator, Text} from "../design-system";
import {Phase, type Runner} from "./runner";
import {openExportMenu, RunHistory} from "./RunHistory";
import {RunLive} from "./RunLive";
import {RunResults} from "./RunResults";
import {RunSetup} from "./RunSetup";

/** What a runner tab does, after its breadcrumb. */
const RUN_KIND = 'Normal test';

/** Collection, folder, Run: as the request tabs' breadcrumb, which this takes the place of. */
function RunBreadcrumb(props: {runner: Runner; onHistory: () => void}) {
    const steps = () => [props.runner.collection, props.runner.folder, props.runner.number ? `Run #${props.runner.number}` : 'Run'].filter(Boolean);
    return (
        <div class="flex flex-none items-center gap-3 px-3 pt-2">
        <div class="flex min-w-0 flex-1 items-center gap-2">
        <Breadcrumb steps={steps()}/>
        {/* the kind of run; a load test will have its own */}
        <Text variant="label" tone="accent" class="flex flex-none items-center gap-2"><Text tone="faint" aria-hidden="true">•</Text>{RUN_KIND}</Text>
        </div>
        <div class="flex flex-none items-center gap-1">
            <Button variant="ghost" size="xs" onClick={() => props.onHistory()}>
                <Icon name={IconName.History} size="sm"/>
                Runner history
            </Button>
            {/* a run that has ended and was kept */}
            <Show when={props.runner.phase === Phase.Done && props.runner.number}>
                <Separator vertical strong class="h-3.5 self-center"/>
                <Button
                    variant="ghost"
                    size="xs"
                    aria-haspopup="menu"
                    onClick={(e) => openExportMenu(e.currentTarget, props.runner.collection, props.runner.number!)}
                >
                    <Icon name={IconName.Export} size="sm"/>
                    Export
                </Button>
            </Show>
        </div>
        </div>
    );
}

/** The content of a runner tab, in place of the request and response panes. */
export function RunnerView(props: {runner: Runner}) {
    const [history, setHistory] = createSignal(false);
    return (
        <Bar edge="none" surface="pane" class="flex min-h-0 flex-1 flex-col">
            <RunBreadcrumb runner={props.runner} onHistory={() => setHistory(true)}/>
            <RunHistory open={history()} collection={props.runner.collection} onClose={() => setHistory(false)}/>
            <Switch fallback={<RunResults runner={props.runner}/>}>
                <Match when={props.runner.phase === Phase.Setup}><RunSetup runner={props.runner}/></Match>
                <Match when={props.runner.phase === Phase.Running}><RunLive runner={props.runner}/></Match>
            </Switch>
        </Bar>
    );
}
