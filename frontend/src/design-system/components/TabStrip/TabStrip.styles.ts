import {Method} from "../../../lib/method";


/** The tab's own button, which holds its name: muted, and in the main colour while shown. */
export const STRIP_TAB_BUTTON = 'focus-ring flex min-w-0 items-center gap-1 pr-7 pl-3 whitespace-nowrap text-muted aria-selected:text-foreground';

// The 2px line along the top of a shown request tab, in its method's colour, softened
// as the full colour is too bright for a line this wide.
export const methodBorder: Record<Method, string> = {
    [Method.Get]: 'border-t-method-get/60',
    [Method.Post]: 'border-t-method-post/60',
    [Method.Put]: 'border-t-method-put/60',
    [Method.Patch]: 'border-t-method-patch/60',
    [Method.Delete]: 'border-t-method-delete/60',
    [Method.Options]: 'border-t-method-options/60',
    [Method.Head]: 'border-t-muted',
    [Method.Query]: 'border-t-muted',
};

/** The line of a method. A file may hold any method, so one without a colour is muted. */
export const borderOfMethod = (method: string) => (methodBorder as Record<string, string | undefined>)[method] ?? 'border-t-muted';
