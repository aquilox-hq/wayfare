// An environment's variables as one JSON object of names and values, for editing as text.
import type {Variable} from "../../bindings/wayfare/internal/store/environment";

/** Stands for a Secret value, which is never shown as text. Left as it is, the value is kept. */
export const SECRET_MARK = '<secret>';

/** The variables as an indented JSON object, Secret values hidden. Rows without a name are left out. */
export function toJson(variables: Variable[]): string {
    const object: Record<string, string> = {};
    for (const v of variables) {
        if (v.key.trim()) object[v.key] = v.secret ? SECRET_MARK : v.value;
    }
    return JSON.stringify(object, null, 2);
}

export type Edited = {variables: Variable[]} | {error: string};

/**
 * The variables a JSON object names, in its order. A name that was there before
 * keeps whether it is off and Secret, and a Secret value left as SECRET_MARK
 * keeps its value. A number or true/false is taken as its text.
 */
export function fromJson(text: string, before: Variable[]): Edited {
    let parsed: unknown;
    try {
        parsed = JSON.parse(text);
    } catch (error) {
        return {error: `It is not valid JSON: ${error instanceof Error ? error.message : String(error)}`};
    }
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
        return {error: 'Write one object of names and values, such as {"baseUrl": "https://api.test"}.'};
    }
    // of two with one name, the last is the one in use, as when sending
    const old = new Map(before.map((v) => [v.key.trim(), v]));
    const variables: Variable[] = [];
    for (const [key, value] of Object.entries(parsed)) {
        if (!key.trim()) return {error: 'Every variable needs a name.'};
        if (typeof value !== 'string' && typeof value !== 'number' && typeof value !== 'boolean') {
            return {error: `The value of “${key}” is not text: write it in quotes.`};
        }
        const was = old.get(key.trim());
        const kept = was?.secret && value === SECRET_MARK;
        variables.push({
            key, value: kept ? was.value : String(value), off: was?.off ?? false, secret: was?.secret ?? false,
            // a value that could not be decrypted is kept too, as its encrypted text
            ...(kept && was.locked ? {locked: was.locked} : {}),
        });
    }
    return {variables};
}
