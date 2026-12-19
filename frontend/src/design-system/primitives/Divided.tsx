import {omit} from "solid-js";
import {Dynamic, type JSX} from "@solidjs/web";

type Props = JSX.HTMLAttributes<HTMLElement> & {
    as?: 'div' | 'ul' | 'ol' | 'section';
    hidden?: boolean;
};

/**
 * A column whose children are ruled off from each other by a hairline, and not
 * at its ends: settings in a section, tests in a list. Its layout goes on `class`.
 */
export function Divided(props: Props) {
    const rest = omit(props, 'as', 'class');
    return <Dynamic component={props.as ?? 'div'} {...rest} class={['divide-y divide-border', props.class]}/>;
}
