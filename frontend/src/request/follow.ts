// What an open tab does when its file is changed or deleted outside the app, as
// by a git pull. Only the rules are here; reloading.ts carries them out.
import type {Request as FileRequest} from "../../bindings/wayfare/internal/store/storage";
import {serverOf} from "../lib/url";
import {keptSecret} from "../lib/variables";
import {AuthType, type OpenRequest, type SignInValues} from "./request";
import {contentOf, fromFile, snapshot, type FileFields} from "./saved";

export enum Follow {
    /** The file is as the tab last knew it, or cannot be read just now. */
    Nothing,
    /** The tab takes what the file holds. */
    Take,
    /** The file changed, and the user decides, as taking it would lose something. */
    Wait,
    /** The file is gone, and nothing is lost with the tab. */
    Close,
    /** The file is gone, and the tab stays as a request not saved. */
    Unsave,
}

type SecretField = 'token' | 'password' | 'keyValue' | 'clientSecret';

/** The secret each way to sign in sends. */
const secretFields: Partial<Record<AuthType, SecretField>> = {
    [AuthType.Bearer]: 'token',
    [AuthType.Basic]: 'password',
    [AuthType.ApiKey]: 'keyValue',
    [AuthType.OAuth2]: 'clientSecret',
};

/** The field that holds a secret typed in the tab, which is in no file; undefined if it has none. */
function typedSecret(request: SignInValues): SecretField | undefined {
    const field = secretFields[request.auth];
    return field && request[field] !== '' && keptSecret(request[field]) === '' ? field : undefined;
}

/**
 * Whether a typed secret can stay when the tab takes these fields: they sign in
 * the same way, have no secret of their own, and send it to the same server. A
 * changed address must not be given a secret that was typed for another.
 */
const mayKeep = (field: SecretField, request: FileFields, next: FileFields) =>
    next.auth === request.auth
    && next[field] === ''
    && serverOf(next.url) === serverOf(request.url)
    && next.tokenUrl === request.tokenUrl;

/** What a tab holds once it takes its file: what the file holds, and the secret typed in the tab if it may stay. */
export function taken(request: FileFields, saved: FileRequest): FileFields {
    const next = fromFile(saved);
    const field = typedSecret(request);
    return field && mayKeep(field, request, next) ? {...next, [field]: request[field]} : next;
}

/**
 * What a saved tab does about its file, given what the newest listing has at its
 * path, if anything, and the files that could not be read.
 */
export function follow(tab: OpenRequest, saved: FileRequest | undefined, problems: string[]): Follow {
    const edited = snapshot(tab) !== tab.snapshot;
    const secret = typedSecret(tab);
    if (!saved) {
        // Go lists a file that it cannot read, such as one with a merge conflict, as "path: why"
        if (problems.some((problem) => problem.startsWith(`${tab.path}: `))) return Follow.Nothing;
        return edited || secret ? Follow.Unsave : Follow.Close;
    }
    if (contentOf(saved) === tab.onDisk) return Follow.Nothing;
    const loses = edited || (secret && !mayKeep(secret, tab, fromFile(saved)));
    return loses ? Follow.Wait : Follow.Take;
}
