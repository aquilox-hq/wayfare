// What an open tab does when its file is changed or deleted outside the app, as
// by a git pull. Only the rules are here; reloading.ts carries them out.
import type {Request as FileRequest} from "../../bindings/wayfare/internal/store/storage";
import {placeText, requestPlace} from "../lib/savedPath";
import {keptSecret} from "../lib/variables";
import {AuthType, type OpenRequest, type SignInValues} from "./request";
import {contentOf, fromFile, snapshot} from "./saved";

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

/** The field that holds a secret typed in the tab, not a {{variable}}; undefined if it has none. */
function typedSecret(request: SignInValues): SecretField | undefined {
    const field = secretFields[request.auth];
    return field && request[field] !== '' && keptSecret(request[field]) === '' ? field : undefined;
}

/**
 * Whether the file at `path` could not be read, given what Go says of the files it
 * could not: "path: why", for one with a merge conflict, or for the folder it is in.
 */
export function cannotRead(path: string, problems: string[]): boolean {
    const {collection, folder} = requestPlace(path);
    const places = [path, collection, placeText({collection, folder})];
    return problems.some((problem) => places.some((place) => problem.startsWith(`${place}: `)));
}

/**
 * What a saved tab does about its file, given what the newest listing has at its
 * path, if anything, its saved secret included, and the files that could not be read.
 */
export function follow(tab: OpenRequest, saved: FileRequest | undefined, problems: string[]): Follow {
    const edited = snapshot(tab) !== tab.snapshot;
    if (!saved) {
        if (tab.path && cannotRead(tab.path, problems)) return Follow.Nothing;
        return edited ? Follow.Unsave : Follow.Close;
    }
    if (contentOf(saved) === tab.onDisk) return Follow.Nothing;
    // Go gives a saved secret back only while the file signs in the same way and to the
    // same server. Without it, the tab would lose the secret, so the user decides.
    const secret = typedSecret(tab);
    const loses = edited || (secret !== undefined && fromFile(saved)[secret] !== tab[secret]);
    return loses ? Follow.Wait : Follow.Take;
}
