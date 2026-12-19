import {omit} from "solid-js";
import type {JSX} from "@solidjs/web";
import {collapse, expand, Icon, IconName} from "../design-system";

type Props = Omit<JSX.HTMLAttributes<HTMLElement>, 'onClick' | 'class' | 'children'> & {
    /** What the summary shows after its arrow. */
    label: JSX.Element;
    /** A heading over rows, such as a day of history: small capitals in `text-faint`. Without it, a row such as a folder. */
    heading?: boolean;
    /** The rows it folds away. */
    children: JSX.Element;
};

/**
 * Rows under a summary that folds them, open to begin with: a folder of saved
 * requests, or a day of history. The rest of the props go on the summary, which
 * is the row that has the focus (data-menu, keys).
 */
export function FoldGroup(props: Props) {
    const rest = omit(props, 'label', 'heading', 'children');
    // set while the rows are folding away, to turn them back if clicked again
    let turnBack: (() => void) | undefined;

    const toggle = (e: MouseEvent & {currentTarget: HTMLElement}) => {
        const details = e.currentTarget.parentElement as HTMLDetailsElement;
        const rows = details.lastElementChild!;
        if (turnBack) {
            // still open, as it closes when the rows are gone: grow them back from where they are
            e.preventDefault();
            turnBack();
            turnBack = undefined;
            delete details.dataset.closing;
        } else if (details.open) {
            // A closing <details> hides its rows at once, so they fold away first and it closes after.
            e.preventDefault();
            // the arrow turns as the rows start to go, not once they are gone
            details.dataset.closing = '';
            turnBack = collapse(rows, () => {
                details.open = false;
                turnBack = undefined;
                delete details.dataset.closing;
            });
        } else {
            // not open yet: the click opens it after this, and then the rows can be measured
            requestAnimationFrame(() => expand(rows));
        }
    };

    return (
        <details open>
            {/* biome-ignore lint/a11y/noStaticElementInteractions: a summary is interactive: it opens its details */}
            <summary
                {...rest}
                class={[
                    // the summary is its row's group, for the buttons that show on its hover or focus
                    'group focus-ring flex min-h-[26px] w-full list-none items-center gap-1 rounded-sm px-2 text-left hover:bg-selected/60 [&::-webkit-details-marker]:hidden',
                    props.heading ? 'type-label text-faint' : 'text-muted',
                ]}
                onClick={toggle}
            >
                {/* the arrow reacts to its own details element, not to one it is inside, and turns back as it starts to close */}
                <Icon name={IconName.CaretRight} size={props.heading ? 'sm' : 'md'} class="motion-safe:transition-transform [details[open]:not([data-closing])>summary>&]:rotate-90"/>
                {props.label}
            </summary>
            <div>{props.children}</div>
        </details>
    );
}
