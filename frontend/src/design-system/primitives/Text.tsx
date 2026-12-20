import {omit} from "solid-js";
import {Dynamic, type JSX} from "@solidjs/web";

/** A type style from the tokens (DESIGN.md, "Type"). */
export type TextVariant = 'title' | 'subtitle' | 'body' | 'strong' | 'small' | 'label' | 'label-sm' | 'code' | 'code-sm' | 'code-dense';
/** A text colour from the tokens. */
export type TextTone = 'default' | 'muted' | 'faint' | 'accent' | 'info' | 'success' | 'warning' | 'danger';
type TextTag = 'span' | 'p' | 'div' | 'h1' | 'h2' | 'h3' | 'h4' | 'ul' | 'ol' | 'li' | 'dt' | 'dd' | 'code' | 'pre' | 'label' | 'small';

// Full class names, so Tailwind can find them.
const variants: Record<TextVariant, string> = {
    title: 'type-title',
    subtitle: 'type-subtitle',
    body: 'type-body',
    strong: 'type-body-strong',
    small: 'type-small',
    label: 'type-label',
    'label-sm': 'type-label-sm',
    code: 'type-code',
    'code-sm': 'type-code-sm',
    'code-dense': 'type-code-dense',
};
const tones: Record<TextTone, string> = {
    default: 'text-foreground',
    muted: 'text-muted',
    faint: 'text-faint',
    accent: 'text-accent',
    info: 'text-info',
    success: 'text-success',
    warning: 'text-warning',
    danger: 'text-danger',
};

/**
 * The classes of a type style and a text colour, for an element that cannot be
 * a Text, such as a <summary> or a control's label.
 */
export function textLook(variant?: TextVariant, tone?: TextTone): string {
    return [variant ? variants[variant] : '', tone ? tones[tone] : ''].filter(Boolean).join(' ');
}

type Props = JSX.HTMLAttributes<HTMLElement> & {
    /** The element; a span unless the text is a paragraph, heading or list item. */
    as?: TextTag;
    /** Left out, the text keeps the type of what it is in. */
    variant?: TextVariant;
    /** Left out, the text keeps the colour of what it is in. */
    tone?: TextTone;
    /** Text a developer would copy, such as a URL or a value: it can be selected. */
    select?: boolean;
    for?: string;
};

/**
 * Text in one of the type styles and text colours. Layout (truncate, alignment,
 * wrapping, margins) goes on its `class`; how it looks comes only from here.
 */
export function Text(props: Props) {
    const rest = omit(props, 'as', 'variant', 'tone', 'select', 'class');
    return (
        <Dynamic
            component={props.as ?? 'span'}
            {...rest}
            class={[
                textLook(props.variant, props.tone),
                {'select-text': props.select},
                props.class,
            ]}
        />
    );
}
