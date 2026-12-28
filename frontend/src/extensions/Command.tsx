import {Clipboard} from "@wailsio/runtime";
import {Card, CopyButton, Text} from "../design-system";
import {failedWith} from "../lib/errors";

/** A command to run in a terminal, with a button that copies it. */
export function Command(props: {line: string; copyLabel: string; onError: (message: string) => void}) {
    const copy = async () => {
        try {
            await Clipboard.SetText(props.line);
            return true;
        } catch (error) {
            props.onError(failedWith('Could not copy.', error));
            return false;
        }
    };
    return (
        <Card surface="field" class="flex w-full items-center gap-3 p-2 pl-3">
            <Text as="code" variant="code-sm" select class="min-w-0 flex-1 break-all">{props.line}</Text>
            <CopyButton label={props.copyLabel} onCopy={copy}/>
        </Card>
    );
}
