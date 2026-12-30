
// A disabled button does not answer the pointer, hence enabled: on each hover.
export const variants = {
    primary: 'border-transparent bg-accent text-accent-ink enabled:hover:brightness-110',
    alert: 'border-transparent bg-danger text-ground enabled:hover:brightness-110',
    secondary: 'border-transparent bg-selected text-foreground enabled:hover:bg-selected-hover',
    outline: 'border-border-strong bg-raised text-foreground enabled:hover:bg-selected',
    ghost: 'border-transparent bg-transparent text-muted enabled:hover:bg-selected enabled:hover:text-foreground',
    danger: 'border-border-strong bg-raised text-danger enabled:hover:border-danger enabled:hover:bg-danger-wash',
    link: 'text-accent underline underline-offset-2 enabled:hover:brightness-110',
    quietLink: 'text-muted underline underline-offset-2 enabled:hover:text-foreground',
};
export const labels = {
    primary: 'type-body',
    alert: 'type-body',
    secondary: 'type-body',
    outline: 'type-body',
    ghost: 'type-small',
    danger: 'type-body',
    link: '', // the type of the line it is in
    quietLink: '',
};
export const sizes = {icon: 'size-7', tool: 'size-6', xs: 'h-6 px-2', sm: 'h-7 px-3', md: 'min-h-9 px-4'};
