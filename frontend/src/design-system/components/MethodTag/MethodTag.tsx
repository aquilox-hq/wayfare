import type {MethodTagProps} from "./MethodTag.types";
import {methodColor, widths} from "./MethodTag.styles";

export function MethodTag(props: MethodTagProps) {
    return (
        <span class={[props.dense ? 'type-code-dense' : 'type-code-sm', 'font-semibold', methodColor[props.method], props.width && widths[props.width], props.class]}>
            {props.method}
        </span>
    );
}
