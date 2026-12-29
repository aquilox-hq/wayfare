/** The HTTP methods a request can be sent with. */
export enum Method {
    Get = 'GET',
    Post = 'POST',
    Put = 'PUT',
    Patch = 'PATCH',
    Delete = 'DELETE',
    Head = 'HEAD',
    Options = 'OPTIONS',
    Query = 'QUERY',
}

/** Every method, in the order the method picker lists them. */
export const METHODS = Object.values(Method);
