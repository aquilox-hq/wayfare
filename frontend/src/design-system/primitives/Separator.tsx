/**
 * A hairline between items: across a column (`horizontal`, the default) or
 * between items in a row (`vertical`), in `border`, or `border-strong` where it
 * divides controls, such as a tool group's buttons. Only a divider, so screen
 * readers skip it. A vertical one is as tall as its row, or with `short` 14px,
 * in the middle of it. Margins go on `class`.
 */
export function Separator(props: {vertical?: boolean; strong?: boolean; short?: boolean; class?: string}) {
    return (
        <span
            aria-hidden="true"
            class={[
                'block flex-none',
                !props.vertical ? 'h-px w-full' : props.short ? 'h-3.5 w-px self-center' : 'w-px self-stretch',
                props.strong ? 'bg-border-strong' : 'bg-border',
                props.class,
            ]}
        />
    );
}
