import {Method} from "../../../lib/method";


/** The tab's own button, which holds its name: muted, and in the main colour while shown. */
export const STRIP_TAB_BUTTON = 'focus-ring flex min-w-0 items-center gap-1 pr-7 pl-3 whitespace-nowrap text-muted aria-selected:text-foreground';

// The 2px line along the top of a shown request tab, in its method's colour.
export const methodBorder: Record<Method, string> = {
    [Method.Get]: 'border-t-method-get',
    [Method.Post]: 'border-t-method-post',
    [Method.Put]: 'border-t-method-put',
    [Method.Patch]: 'border-t-method-patch',
    [Method.Delete]: 'border-t-method-delete',
    [Method.Query]: 'border-t-muted',
};
