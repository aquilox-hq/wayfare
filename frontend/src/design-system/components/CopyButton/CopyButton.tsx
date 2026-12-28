import {createSignal, onSettled, Show} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import {Button} from "../Button";
import type {CopyButtonProps} from "./CopyButton.types";

/** How long it says that it copied, in milliseconds. */
const SAID_FOR = 2000;

/** A button that copies something, and says so for two seconds, as nothing else on the screen would. */
export function CopyButton(props: CopyButtonProps) {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const [copied, setCopied] = createSignal(false);
    onSettled(() => () => clearTimeout(timer));

    const copy = async () => {
        clearTimeout(timer);
        setCopied(await props.onCopy());
        timer = setTimeout(() => setCopied(false), SAID_FOR);
    };
    return (
        <>
            <Button
                size={props.iconOnly ? 'icon' : 'sm'}
                variant={props.variant ?? 'outline'}
                // as wide as "Copied" needs, so that what is beside it stays where it is
                class={['flex-none', {'min-w-22': !props.iconOnly}]}
                aria-label={props.label}
                title={props.iconOnly ? (copied() ? 'Copied' : props.label) : undefined}
                onClick={() => void copy()}
            >
                <Icon name={copied() ? IconName.Check : IconName.Copy} size="sm"/>
                <Show when={!props.iconOnly}>{copied() ? 'Copied' : props.text ?? 'Copy'}</Show>
            </Button>
            <span role="status" class="sr-only">{copied() ? 'Copied' : ''}</span>
        </>
    );
}
