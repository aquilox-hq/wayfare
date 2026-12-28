import {For, Show} from "solid-js";
import {Button, EmptyState, Input, Text} from "../design-system";
import {createKeepingFocus} from "../extensions/keepFocus";
import {PageSection} from "../extensions/PageSection";
import {allowMoreSends, allowServer, mcp, removeServer} from "./mcp";

/** Which servers agents may send to, those they were refused, and how much they sent. */
export function ServersPanel(props: {shown: boolean}) {
    let panel!: HTMLDivElement;
    let field!: HTMLInputElement;
    // a row goes as its button is pressed
    const keepingFocus = createKeepingFocus(() => props.shown, () => panel);
    const asked = () => mcp()?.asked ?? [];
    const servers = () => mcp()?.servers ?? [];
    const sent = () => mcp()?.sent ?? 0;

    const add = async () => {
        const server = field.value.trim();
        // what was refused stays in the field, to be corrected
        if (server && await allowServer(server)) field.value = '';
    };

    return (
        <div ref={panel} class="flex flex-col gap-4">
            <Show when={asked().length}>
                <section class="flex flex-col gap-2">
                    <Text as="h4" variant="label" tone="warning">Asked for</Text>
                    <Text as="p" tone="muted">Agents wanted to send to these, and were refused. Allow only a server that you know: an agent can be misled by what it reads.</Text>
                    <ul class="flex flex-col gap-2">
                        <For each={asked()}>
                            {(server) => (
                                <li class="flex items-center gap-2">
                                    <Text variant="code" select class="min-w-0 flex-1 break-all">{server}</Text>
                                    <Button size="sm" variant="ghost" class="flex-none" aria-label={`Dismiss ${server}`} onClick={() => void keepingFocus(() => removeServer(server))}>Dismiss</Button>
                                    <Button size="sm" variant="outline" class="flex-none" aria-label={`Allow ${server}`} onClick={() => void keepingFocus(() => allowServer(server))}>Allow</Button>
                                </li>
                            )}
                        </For>
                    </ul>
                </section>
            </Show>

            <section class="flex flex-col gap-2">
                <Text as="h4" variant="label" tone="muted">Agents may send to</Text>
                <Text as="p" tone="muted">Any other server is refused, and so is one named in a protected environment, even if it is here. localhost is this computer.</Text>
                <Show when={servers().length} fallback={<EmptyState>No servers, so agents cannot send anything.</EmptyState>}>
                    <ul class="flex flex-col gap-2">
                        <For each={servers()}>
                            {(server) => (
                                <li class="flex items-center gap-2">
                                    <Text variant="code" select class="min-w-0 flex-1 break-all">{server}</Text>
                                    <Button size="sm" variant="ghost" class="flex-none" aria-label={`Remove ${server}`} onClick={() => void keepingFocus(() => removeServer(server))}>Remove</Button>
                                </li>
                            )}
                        </For>
                    </ul>
                </Show>
                <form class="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); void add(); }}>
                    <Input ref={(el: HTMLInputElement) => { field = el; }} class="min-w-0 flex-1" aria-label="Server to allow" placeholder="https://api.example.com"/>
                    <Button type="submit" class="flex-none">Allow</Button>
                </form>
            </section>

            <PageSection title="Limit">
                <div class="flex items-center justify-between gap-4">
                    <span class="flex min-w-0 flex-col">
                        {sent().toLocaleString()} of {(mcp()?.maxSent ?? 0).toLocaleString()} requests sent in the last hour
                        <Text variant="small" tone="muted">It stops an agent that is caught in a loop. Allow more starts the count again.</Text>
                    </span>
                    <Button size="sm" variant="outline" class="flex-none" disabled={!sent()} onClick={() => void allowMoreSends()}>Allow more</Button>
                </div>
            </PageSection>
        </div>
    );
}
