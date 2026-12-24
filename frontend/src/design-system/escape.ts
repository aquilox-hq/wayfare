// Escape closes what is open over the screen, wherever the focus is: a popup can stay open
// without it, and would then never hear the key. Modal needs none of this, as <dialog> has it.

/** What closes each open popup, the newest last. */
const closers: (() => void)[] = [];

function onKey(e: KeyboardEvent) {
    // while a word is being composed, Escape is the input method's
    if (e.key !== 'Escape' || e.isComposing) return;
    // for the popup alone, not the dialog it may be in
    e.preventDefault();
    e.stopPropagation();
    closers.at(-1)?.();
}

/** Has Escape call `close`, before any popup opened earlier. Call it as a popup opens; it returns what ends it. */
export function onEscape(close: () => void) {
    if (!closers.length) document.addEventListener('keydown', onKey, true);
    closers.push(close);
    return () => {
        const at = closers.lastIndexOf(close);
        if (at < 0) return;
        closers.splice(at, 1);
        if (!closers.length) document.removeEventListener('keydown', onKey, true);
    };
}
