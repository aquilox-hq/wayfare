import {Button} from "../design-system";
import {UpdateAction} from "../lib/updates";
import {runUpdateAction, view} from "./updates";

/** The next step of an update: one button for every step, so that it keeps the focus as its label changes. */
export function StepButton(props: {
    /** At the foot of a dialog, which this closes: as high as the button beside it. */
    onPress?: () => void;
    /** Does the work, where it can take this button away. */
    keepingFocus?: (work: () => unknown) => Promise<void>;
}) {
    const action = () => view().button?.action;
    // the step that leads to the new version stands out
    const leads = () => action() === UpdateAction.Download || action() === UpdateAction.Restart;
    const press = () => {
        const next = action();
        if (!next) return;
        props.onPress?.();
        const work = () => runUpdateAction(next);
        void (props.keepingFocus ? props.keepingFocus(work) : work());
    };
    return (
        <Button
            size={props.onPress ? 'md' : 'sm'}
            variant={leads() ? 'primary' : 'outline'}
            external={action() === UpdateAction.Releases}
            aria-disabled={action() ? undefined : 'true'}
            onClick={press}
        >
            {view().button?.label}
        </Button>
    );
}
