import {createSignal, Show} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Button, Icon, IconName, Text} from "../design-system";
import {settings} from "../settings/settings";
import {Menu} from "../shell/menus";
import {BodyPanel} from "./BodyPanel";
import {createBodyState} from "./bodyState";
import {mediaType} from "./bodyView";
import {EmptyResponse} from "./EmptyResponse";
import {FullBody} from "./FullBody";
import {TimingChart, TIMING_DONE, TIMING_ID} from "./TimingChart";

export function ResponseBody(props: {response: HttpResponse; fresh: boolean; timingOpen: boolean; onToggleTiming: () => void}) {
    const body = createBodyState(() => props.response);
    const [full, setFull] = createSignal(false);
    // Turned off in Settings, the chart and its button are not drawn at all.
    const timingShown = () => settings().showTiming;
    // The button is in the body's bar, so with no body the chart stays.
    const timingHidden = () => !timingShown() || (!props.timingOpen && props.response.body !== '');
    const toggleLabel = () => (props.timingOpen ? 'Hide timing' : 'Show timing');
    // the body follows the status line in, and waits for the timing chart if that is showing;
    // will-change gives it a layer of its own, so that the fade is not repainted at every frame
    const entrance = () => (props.fresh ? 'motion-safe:animate-reveal motion-safe:will-change-[opacity]' : '');
    // one more in the chart's run: the bar, then the body a third of a beat behind it
    const after = (step = 0) => (props.fresh ? {'animation-delay': `calc(${timingHidden() ? '0ms' : TIMING_DONE} + var(--motion) * ${step})`} : {});

    return (
        <>
            <Show when={timingShown()}>
                <TimingChart response={props.response} fresh={props.fresh} hidden={timingHidden()}/>
            </Show>
            <Show
                when={props.response.body}
                fallback={
                    <EmptyResponse icon class={entrance()} style={after()}>
                        <Text as="p" tone="faint" class="text-center">The response has no body.</Text>
                    </EmptyResponse>
                }
            >
                <BodyPanel
                    body={body}
                    entrance={entrance()}
                    delay={after}
                    onFullScreen={() => setFull(true)}
                    lead={
                        <>
                            <Show when={timingShown()}>
                                <Button
                                    variant="ghost"
                                    size="tool"
                                    class="-ml-1 flex-none"
                                    aria-label={toggleLabel()}
                                    title={toggleLabel()}
                                    aria-expanded={props.timingOpen ? 'true' : 'false'}
                                    aria-controls={TIMING_ID}
                                    onClick={() => props.onToggleTiming()}
                                >
                                    {/* the chart is above: up puts it away, down brings it back */}
                                    <Icon name={IconName.CaretDown} size="sm" class={{'rotate-180': props.timingOpen}}/>
                                </Button>
                            </Show>
                            <Text as="h2" variant="label" tone="muted" class="flex-none">Body data</Text>
                            <Text as="code" variant="code-sm" tone="faint" class="truncate" data-menu={Menu.Text}>{mediaType(props.response)}</Text>
                        </>
                    }
                />
                <FullBody body={body} open={full()} onClose={() => setFull(false)}/>
            </Show>
        </>
    );
}
