/**
 * A hairline between items: across a column (`horizontal`, the default) or
 * between items in a row (`vertical`), in `border`, or `border-strong` where it
 * divides controls, such as a tool group's buttons. Only a divider, so screen
 * readers skip it. Its length or margins go on `class`.
 */
export function Separator(props: {vertical?: boolean; strong?: boolean; class?: string}) {
    return (
        <span
            aria-hidden="true"
            class={[
                'block flex-none',
                props.vertical ? 'w-px self-stretch' : 'h-px w-full',
                props.strong ? 'bg-border-strong' : 'bg-border',
                props.class,
            ]}
        />
    );
}
