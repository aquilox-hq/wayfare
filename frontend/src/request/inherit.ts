// The sign-in a request takes from the folder or collection around it.
import * as file from "../../bindings/wayfare/internal/store/storage";
import {currentCollection, library} from "../collections/collections";
import {nearestSetting} from "../lib/inherit";
import {AuthType, type OpenRequest, type SignInValues} from "./request";
import {fromSignIn, noSignIn} from "./saved";

/**
 * The nearest folder or collection, from `place` outwards, that says how to sign
 * in, and what it says. One set to inherit says nothing of its own.
 */
export function parentSignIn(place: string) {
    const signIns = library().signIns ?? {};
    const dir = nearestSetting(place, (at) => signIns[at] !== undefined && signIns[at].auth !== file.AuthType.AuthInherit);
    return dir === undefined ? undefined : {dir, values: fromSignIn(signIns[dir]!)};
}

/** Where a request is, or would be saved: what it inherits from. */
export const directoryOf = (request: OpenRequest) =>
    request.path === undefined ? request.place ?? currentCollection() : request.path.slice(0, request.path.lastIndexOf('/'));

/** A sign-in with its inheritance followed: what is really sent from `place`. */
export function resolved(values: SignInValues, place: string): SignInValues {
    if (values.auth !== AuthType.Inherit) return values;
    return parentSignIn(place)?.values ?? noSignIn();
}

/** A request as it is sent: signing in with what it inherits, if it does. */
export const effective = (request: OpenRequest): OpenRequest =>
    request.auth === AuthType.Inherit ? {...request, ...resolved(request, directoryOf(request))} : request;
