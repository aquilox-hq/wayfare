import type {Method} from "../../../lib/method";
import type {MethodWidth} from "./MethodTag.styles";

export type MethodTagProps = {
    method: Method;
    width?: MethodWidth;
    /** On a 16px line (`code-dense`), not 18px, for a row of a dense log such as the console's. */
    dense?: boolean;
    class?: string;
};
