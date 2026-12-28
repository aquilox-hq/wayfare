import {For, Show} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import {Separator} from "../../primitives/Separator";
import type {BreadcrumbProps} from "./Breadcrumb.types";

/**
 * Where something is kept, as places then its name: collection > folder > request.
 * The last step is the current one; a long name gives way before the places do,
 * and the note before either.
 */
export function Breadcrumb(props: BreadcrumbProps) {
    return (
        <nav class={['flex h-5 min-w-0 items-center gap-1 type-small text-faint', props.class]} aria-label="Breadcrumb">
            <ol class="flex min-w-0 items-center gap-1">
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
            <Show when={props.note}>
                {/* it starts from no width and takes what is left, so the names never make room for it */}
                {(note) => (
                    <span class="ml-2 flex min-w-0 flex-1 basis-0 items-center gap-1.5 overflow-hidden" title={`${note().text} · ${note().strong}`}>
                        <Separator vertical strong class="my-auto mr-1.5 h-3.5"/>
                        <Icon name={IconName.History} size="xs" class="flex-none"/>
                        <span class="min-w-0 truncate">{note().text} · <strong class="font-semibold text-muted">{note().strong}</strong></span>
                    </span>
                )}
            </Show>
        </nav>
    );
}
