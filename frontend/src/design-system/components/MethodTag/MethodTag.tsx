import type {MethodTagProps} from "./MethodTag.types";
import {colorOfMethod, widthOfMethod} from "./MethodTag.styles";

export function MethodTag(props: MethodTagProps) {
    return (
        <span class={[props.dense ? 'type-code-dense' : 'type-code-sm', 'font-semibold', colorOfMethod(props.method), props.width && widthOfMethod(props.method, props.width), props.class]}>
            {props.method}
        </span>
    );
}
