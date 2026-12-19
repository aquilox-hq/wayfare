import {javascript} from "@codemirror/lang-javascript";

export const parser = javascript().language.parser;

const SHOWN = 24; // characters of the code that is quoted in a message

/**
 * The first syntax error in a script, if any, as `at` (a character offset) and
 * a message that fits after "Line 3:". The parser recovers from a mistake and
 * goes on, so this says where the code stopped making sense, not why.
 */
export function checkJavaScript(text: string): {at: number; message: string} | undefined {
    if (!text.trim()) return undefined;
    let found: {at: number; message: string} | undefined;
    parser.parse(text).iterate({
        enter: (node) => {
            if (found || !node.type.isError) return;
            const code = text.slice(node.from, node.to).trim();
            found = {
                at: node.from,
                message: code ? `unexpected "${code.length > SHOWN ? `${code.slice(0, SHOWN)}…` : code}"` : 'something is missing here',
            };
        },
    });
    return found;
}
