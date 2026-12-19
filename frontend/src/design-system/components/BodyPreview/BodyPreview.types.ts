/** What a body that is drawn as it is can be. */
export type BodyKind = 'image' | 'pdf';

export type BodyPreviewProps = {
    kind: BodyKind;
    /** The address the app serves the body at, never the server's own. */
    src: string;
};
