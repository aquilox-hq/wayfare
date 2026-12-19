import type {InputProps} from "../Input";

export type VariableInputProps = Omit<InputProps, 'value' | 'onInput' | 'cell' | 'class'> & {
    value: string;
    /** The names suggested while a `{{name}}` is typed. */
    variables: string[];
    onInput: (event: InputEvent & {currentTarget: HTMLInputElement}) => void;
};
