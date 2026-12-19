import type {InputProps} from "../Input";

export type VariableInputProps = Omit<InputProps, 'value' | 'onInput' | 'class'> & {
    value: string;
    /** The names suggested while a `{{name}}` is typed. */
    variables: string[];
    /** Leaves room at the right for a button laid over the field. */
    endRoom?: boolean;
    onInput: (event: InputEvent & {currentTarget: HTMLInputElement}) => void;
};
