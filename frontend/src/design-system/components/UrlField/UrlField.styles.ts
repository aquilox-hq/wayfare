import type {UrlPart} from "../../../lib/url";

export const partClass: Record<UrlPart['kind'], string> = {
    plain: '',
    variable: 'rounded-xs bg-accent-wash text-accent shadow-[0_0_0_3px_var(--accent-wash)]',
    name: 'text-soft',
    value: 'text-brand', // not the accent, which a theme may make any colour
};

// A variable with no value: underlined as a mistake is, so not told by colour alone.
export const unknownVariable = 'rounded-xs bg-danger-wash text-danger underline decoration-wavy underline-offset-4';

// What Tab would write, not yet in the field.
export const preview = 'text-faint';

// The input and the highlighted copy under it must use identical text metrics.
export const text = 'px-3 type-code [font-variant-ligatures:none]';
