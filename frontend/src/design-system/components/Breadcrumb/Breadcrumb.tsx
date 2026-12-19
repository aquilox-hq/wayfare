import {For, Show} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import type {BreadcrumbProps} from "./Breadcrumb.types";

/**
 * Where something is kept, as places then its name: collection > folder > request.
 * The last step is the current one; a long name gives way before the places do.
 */
export function Breadcrumb(props: BreadcrumbProps) {
    return (
        <nav class={['min-w-0', props.class]} aria-label="Breadcrumb">
            <ol class="flex h-5 min-w-0 items-center gap-1 type-small text-faint">
                <For each={props.steps} keyed={false}>
                    {(step, index) => {
                        const last = () => index === props.steps.length - 1;
                        return (
                            <li class={['flex items-center gap-1', last() ? 'min-w-0' : 'max-w-40 flex-none']} aria-current={last() ? 'page' : 'false'}>
                                <span class={['min-w-0 truncate', {'text-foreground': last()}]}>{step()}</span>
                                <Show when={!last()}>
                                    <Icon name={IconName.CaretRight} size="xs" class="text-faint"/>
                                </Show>
                            </li>
                        );
                    }}
                </For>
            </ol>
        </nav>
    );
}
