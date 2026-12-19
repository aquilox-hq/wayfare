import {For, Show} from "solid-js";
import {Phase, type Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Button} from "../design-system";
import {openSettings, SettingId} from "../dialogs/dialogs";
import {formatPhase} from "../lib/format";
import {Menu} from "../shell/menus";

export const TIMING_ID = 'response-timing';

const PHASES = [Phase.PhaseDNS, Phase.PhaseTCP, Phase.PhaseTLS, Phase.PhaseWaiting, Phase.PhaseDownload];

const phaseClass: Record<Phase, string> = {
    [Phase.$zero]: '',
    [Phase.PhaseDNS]: 'bg-timing-dns',
    [Phase.PhaseTCP]: 'bg-timing-tcp',
    [Phase.PhaseTLS]: 'bg-timing-tls',
    [Phase.PhaseWaiting]: 'bg-timing-waiting',
    [Phase.PhaseDownload]: 'bg-timing-download',
};

/** The phase that took longest, and its share of the whole send. */
function slowest(response: HttpResponse) {
    const length = (t: {start: number; end: number}) => t.end - t.start;
    const [first, ...rest] = response.timing ?? [];
    if (!first) return undefined;
    const found = rest.reduce((a, b) => (length(b) > length(a) ? b : a), first);
    return {phase: found.phase, share: Math.round((length(found) / response.duration) * 100)};
}

// one row after another, in the order of the phases
const delay = (index: number) => ({'animation-delay': `calc(var(--motion) * ${index / 3})`});

/** When the body follows the chart: as the last row starts, so that the one runs into the other with no gap. */
export const TIMING_DONE = `calc(var(--motion) * ${PHASES.length / 3})`;

/**
 * Where the time of a send went. Without a response, and for a phase a send did
 * not have, a row is dimmed with a dot for its time. A fresh response lights the
 * others up in turn.
 */
export function TimingChart(props: {response?: HttpResponse; fresh?: boolean; hidden?: boolean; class?: string}) {
    const percent = (ms: number) => (ms / props.response!.duration) * 100;

    return (
        // biome-ignore lint/a11y/useSemanticElements: a named part of the pane, not a form's fieldset
        <div id={TIMING_ID} class={['flex-none border-b border-border p-3 type-small text-muted', props.class]} role="group" aria-label="Timing" hidden={props.hidden}>
            <For each={PHASES}>
                {(phase, index) => {
                    const timing = () => props.response?.timing?.find((t) => t.phase === phase);
                    const arriving = () => ({'motion-safe:animate-undim': props.fresh && timing() !== undefined});
                    return (
                        <div class="grid h-[19px] grid-cols-[66px_1fr_64px] items-center">
                            <span class={[{'opacity-40': !timing()}, arriving()]} style={delay(index())}>{phase}</span>
                            <span class="relative h-1.5 rounded-full bg-selected/60">
                                <Show when={timing()}>
                                    {(t) => (
                                        <span
                                            // at least 2px, so that a very short phase can still be seen
                                            class={['absolute h-full min-w-0.5 rounded-full', phaseClass[phase], {'motion-safe:animate-reveal': props.fresh}]}
                                            style={{left: `${percent(t().start)}%`, width: `${percent(t().end - t().start)}%`, ...delay(index())}}
                                        />
                                    )}
                                </Show>
                            </span>
                            <Show when={timing()} fallback={<span class="text-center type-code-sm opacity-40">·</span>}>
                                {(t) => (
                                    <span class="grid type-code-sm">
                                        {/* the dot gives way to the time, in the same place */}
                                        <Show when={props.fresh}>
                                            <span class="col-start-1 row-start-1 text-center opacity-0 motion-safe:animate-leave" style={delay(index())} aria-hidden="true">·</span>
                                        </Show>
                                        <span class={['col-start-1 row-start-1 text-right select-text', {'motion-safe:animate-reveal': props.fresh}]} style={delay(index())}>
                                            {formatPhase(t().end - t().start)}
                                        </span>
                                    </span>
                                )}
                            </Show>
                        </div>
                    );
                }}
            </For>
            <Show when={props.response?.reused}>
                <p class={['pt-2 leading-4 text-muted', {'motion-safe:animate-reveal': props.fresh}]} style={delay(PHASES.length)}>
                    Sent over a connection already open.{' '}
                    <Button variant="link" onClick={() => openSettings(SettingId.ReuseConnections)}>
                        Change in settings
                    </Button>
                </p>
            </Show>
            <Show when={props.response && slowest(props.response)}>
                {(longest) => (
                    <p class={[props.response!.reused ? 'pt-0.5' : 'pt-2', 'leading-4 text-faint select-text', {'motion-safe:animate-reveal': props.fresh}]} style={delay(PHASES.length)} data-menu={Menu.Text}>
                        <Show
                            when={longest().phase === Phase.PhaseWaiting}
                            fallback={<>{longest().phase} took the longest: {longest().share}% of the round trip.</>}
                        >
                            Waiting on <code class="type-code-sm leading-4! text-muted">{props.response!.host}</code> accounted
                            for {longest().share}% of the round trip.
                        </Show>
                    </p>
                )}
            </Show>
        </div>
    );
}
