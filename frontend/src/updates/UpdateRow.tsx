import {Show} from "solid-js";
import {ActionRow, ErrorText, Icon, IconName, StatusIcon, Text} from "../design-system";
import {StepButton} from "./StepButton";
import {update, UpdateState, view} from "./updates";

/** Whether the app is up to date, in About, while there is no new version. A check that finds one takes this row away. */
export function UpdateRow(props: {keepingFocus: (work: () => unknown) => Promise<void>}) {
    const is = (state: UpdateState) => update().state === state;
    const lead = () => (
        <>
            <Show when={is(UpdateState.Checking)}>
                <Icon name={IconName.Spinner} size="sm" tone="muted" class="animate-spin motion-reduce:animate-none"/>
            </Show>
            <Show when={is(UpdateState.Latest)}><StatusIcon variant="success"/></Show>
        </>
    );
    return (
        <ActionRow
            as="li"
            lead={lead()}
            title={
                <Show when={!view().problem} fallback={<ErrorText>{view().problem}</ErrorText>}>
                    <Text role="status" tone={is(UpdateState.Latest) ? 'success' : is(UpdateState.Checking) ? 'muted' : 'default'}>{view().text}</Text>
                </Show>
            }
        >
            <StepButton keepingFocus={props.keepingFocus}/>
        </ActionRow>
    );
}
