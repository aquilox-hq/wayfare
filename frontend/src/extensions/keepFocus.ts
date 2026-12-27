/**
 * For a page whose buttons take each other's place, such as Install and Uninstall. What it
 * returns does some work that takes away the button pressed, and then gives the focus to the
 * first button now in `actions`, if the page is still shown and the focus was not moved meanwhile.
 */
export function createKeepingFocus(shown: () => boolean, actions: () => HTMLElement) {
    const refocus = () => requestAnimationFrame(() => {
        if (shown() && document.activeElement === document.body) actions().querySelector('button')?.focus();
    });
    return async (work: () => unknown) => {
        const done = work();
        // the button may go at once, and another when the work is done
        refocus();
        await done;
        refocus();
    };
}
