// Enough of HTML and XML to colour them: tags, attributes, values and comments.
import {StreamLanguage, type StringStream} from "@codemirror/language";

type State = {
    in: 'text' | 'tag' | 'comment' | 'value' | 'raw';
    quote: string;
    /** The element being opened, if what it holds is not markup. */
    raw: string;
};

/** Move past `end`, or to the end of the line if it is not there. */
function through(stream: StringStream, end: string) {
    if (!stream.skipTo(end)) {
        stream.skipToEnd();
        return false;
    }
    return stream.match(end) as boolean;
}

function token(stream: StringStream, state: State): string | null {
    switch (state.in) {
        case 'comment':
            if (through(stream, '-->')) state.in = 'text';
            return 'comment';
        case 'value':
            if (through(stream, state.quote)) state.in = 'tag';
            return 'string';
        case 'raw': {
            // a script or a style: left plain, up to its end tag
            const end = stream.string.toLowerCase().indexOf(`</${state.raw}`, stream.pos);
            if (end === stream.pos) {
                state.in = 'text';
                state.raw = '';
                return token(stream, state);
            }
            if (end < 0) stream.skipToEnd();
            else stream.pos = end;
            return null;
        }
        case 'tag': {
            if (stream.eatSpace()) return null;
            if (stream.match(/^\/?>/)) {
                state.in = state.raw && stream.current() === '>' ? 'raw' : 'text';
                return 'tagName';
            }
            const quote = stream.match(/^["']/) as RegExpMatchArray | null;
            if (quote) {
                state.quote = quote[0];
                state.in = 'value';
                return 'string';
            }
            if (stream.match(/^[^\s=/>"']+/)) return 'attributeName';
            stream.next();
            return null;
        }
        default: {
            if (stream.match('<!--')) {
                state.in = 'comment';
                return 'comment';
            }
            if (stream.match(/^<[!?][^>]*>?/)) return 'meta';
            const tag = stream.match(/^<(\/?)([A-Za-z_:][^\s/>]*)/) as RegExpMatchArray | null;
            if (tag) {
                state.in = 'tag';
                state.raw = !tag[1] && /^(script|style)$/i.test(tag[2]) ? tag[2].toLowerCase() : '';
                return 'tagName';
            }
            stream.next();
            stream.eatWhile(/[^<]/);
            return null;
        }
    }
}

export const markup = StreamLanguage.define<State>({
    startState: () => ({in: 'text', quote: '', raw: ''}),
    token,
});
