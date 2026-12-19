import {For, Show} from "solid-js";
import {Phase, type Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Bar, Button, Text, textLook, Track, TrackFill, type TrackTone} from "../design-system";
import {openSettings, SettingId} from "../dialogs/dialogs";
import {formatPhase} from "../lib/format";
import {Menu} from "../shell/menus";

export const TIMING_ID = 'response-timing';

const PHASES = [Phase.PhaseDNS, Phase.PhaseTCP, Phase.PhaseTLS, Phase.PhaseWaiting, Phase.PhaseDownload];

const phaseTone: Record<Phase, TrackTone> = {
    [Phase.$zero]: 'neutral',
    [Phase.PhaseDNS]: 'dns',
    [Phase.PhaseTCP]: 'tcp',
    [Phase.PhaseTLS]: 'tls',
    [Phase.PhaseWaiting]: 'waiting',
    [Phase.PhaseDownload]: 'download',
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
        <Bar edge="bottom" id={TIMING_ID} class={['flex-none p-3', textLook('small', 'muted'), props.class]} role="group" aria-label="Timing" hidden={props.hidden}>
            <For each={PHASES}>
                {(phase, index) => {
                    const timing = () => props.response?.timing?.find((t) => t.phase === phase);
                    const arriving = () => ({'motion-safe:animate-undim': props.fresh && timing() !== undefined});
                    return (
                        <div class="grid h-5 grid-cols-[66px_1fr_64px] items-center">
                            <Text tone={timing() ? undefined : 'faint'} class={arriving()} style={delay(index())}>{phase}</Text>
                            <Track>
                                <Show when={timing()}>
                                    {(t) => (
                                        <TrackFill
                                            tone={phaseTone[phase]}
                                            class={{'motion-safe:animate-reveal': props.fresh}}
                                            style={{left: `${percent(t().start)}%`, width: `${percent(t().end - t().start)}%`, ...delay(index())}}
                                        />
                                    )}
                                </Show>
                            </Track>
                            <Show when={timing()} fallback={<Text variant="code-sm" tone="faint" class="text-center">·</Text>}>
                                {(t) => (
                                    <Text variant="code-sm" class="grid">
                                        {/* the dot gives way to the time, in the same place */}
                                        <Show when={props.fresh}>
                                            <span class="col-start-1 row-start-1 text-center opacity-0 motion-safe:animate-leave" style={delay(index())} aria-hidden="true">·</span>
                                        </Show>
                                        <span class={['col-start-1 row-start-1 text-right select-text', {'motion-safe:animate-reveal': props.fresh}]} style={delay(index())}>
                                            {formatPhase(t().end - t().start)}
                                        </span>
                                    </Text>
                                )}
                            </Show>
                        </div>
                    );
                }}
            </For>
            <Show when={props.response?.reused}>
                <p class={['pt-2', {'motion-safe:animate-reveal': props.fresh}]} style={delay(PHASES.length)}>
                    Sent over a connection already open.{' '}
                    <Button variant="link" onClick={() => openSettings(SettingId.ReuseConnections)}>
                        Change in settings
                    </Button>
                </p>
            </Show>
            <Show when={props.response && slowest(props.response)}>
                {(longest) => (
                    <p class={[props.response!.reused ? 'pt-0.5' : 'pt-2', textLook(undefined, 'faint'), 'select-text', {'motion-safe:animate-reveal': props.fresh}]} style={delay(PHASES.length)} data-menu={Menu.Text}>
                        <Show
                            when={longest().phase === Phase.PhaseWaiting}
                            fallback={<>{longest().phase} took the longest: {longest().share}% of the round trip.</>}
                        >
                            Waiting on <Text as="code" variant="code-sm" tone="muted">{props.response!.host}</Text> accounted
                            for {longest().share}% of the round trip.
                        </Show>
                    </p>
                )}
            </Show>
        </Bar>
    );
}
