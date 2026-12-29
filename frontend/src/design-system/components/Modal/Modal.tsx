import {createEffect} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import type {ModalProps, ModalActionsProps} from "./Modal.types";

/**
 * The modal dialog on screen, if there is one. It leaves the rest of the window
 * dead to the pointer and keys, so window-wide shortcuts wait for it to close.
 */
export const shownModal = () => document.querySelector<HTMLDialogElement>('dialog[open]');

/**
 * A dialog over the app, built on <dialog> so that focus stays inside it,
 * Escape closes it and focus returns to where it was.
 */
export function Modal(props: ModalProps) {
    let dialog!: HTMLDialogElement;
    let heading!: HTMLHeadingElement;

    createEffect(
        () => props.open,
        (open) => {
            if (open && !dialog.open) {
                dialog.showModal();
                // showModal picks the close button. Start where the content asks to (on the
                // control inside, if it marks a row: its input before a button, as a link
                // may stand in the row's title), its text selected if it is a field, or
                // else on the title, so that nothing looks chosen.
                const asked = dialog.querySelector<HTMLElement>('[data-autofocus]');
                const start = asked?.querySelector<HTMLElement>('input') ?? asked?.querySelector<HTMLElement>('button') ?? asked ?? heading;
                start.focus();
                if (start instanceof HTMLInputElement) start.select();
            } else if (!open && dialog.open) dialog.close();
        },
    );

    return (
        <dialog
            ref={dialog}
            class={[
                'm-auto rounded-lg border border-border bg-pane text-foreground backdrop:bg-scrim',
                'motion-safe:open:animate-dialog motion-safe:backdrop:animate-fade',
                // flex only while open: a closed dialog must stay undisplayed
                props.size === 'full' ? 'h-[calc(100vh-64px)] max-h-none w-[calc(100vw-64px)] max-w-none flex-col overflow-hidden open:flex' : props.size === 'xl' ? 'w-[min(1040px,calc(100vw-64px))]' : props.size === 'lg' ? 'w-190' : 'w-115',
            ]}
            aria-label={props.title}
            onClose={() => props.onClose()}
            // The dialog has no padding, so only a press on the backdrop targets it.
            onPointerDown={(e) => { if (e.target === dialog) dialog.close(); }}
        >
            <div class={['flex h-9 flex-none items-center justify-between border-b border-border pl-4', {'bg-surface': props.sidebar}]}>
                <h2 ref={heading} tabindex={-1} class="flex items-center gap-2 type-body-strong outline-none">
                    {props.icon ? (
                        <Icon name={props.icon!} class="text-muted"/>
                    ) : null}
                    {props.title}
                </h2>
                {/* fills the header's corner; its own corner follows the dialog's, inside the border */}
                <button
                    type="button"
                    class="focus-ring flex h-full w-10 flex-none items-center justify-center rounded-tr-lg-inset text-muted hover:bg-selected hover:text-foreground"
                    aria-label="Close"
                    onClick={() => dialog.close()}
                >
                    <Icon name={IconName.Close}/>
                </button>
            </div>
            <div class={props.size === 'full' ? 'flex min-h-0 flex-1 flex-col' : {'p-4': props.size !== 'lg' && props.size !== 'xl'}}>{props.children}</div>
        </dialog>
    );
}

/**
 * The row of buttons that ends a dialog, right-aligned, primary last. A button
 * that stands apart, such as Discard changes, takes `class="mr-auto"`.
 */
export function ModalActions(props: ModalActionsProps) {
    return <div class="flex justify-end gap-2">{props.children}</div>;
}
