import {For, Match, Show, Switch} from "solid-js";
import {Kind} from "../../bindings/wayfare/internal/core/bodytools";
import {Level} from "../../bindings/wayfare/internal/core/script";
import {Card, CountChip, Disclosure, MethodTag, Text} from "../design-system";
import {byteLength, type ConsoleRow, cutNote, type Entry, hopTexts, isCut, LEVEL_TONES, logTime, RowKind} from "../lib/console";
import {formatSize, formatTime, statusVariant} from "../lib/format";
import type {Method} from "../lib/method";
import {countTests, countText, testsStatus} from "../lib/tests";
import {Menu} from "../shell/menus";

/** The id of the part a request row opens, which its Disclosure names. */
const detailId = (entry: Entry) => `console-entry-${entry.id}`;

/** When a send started, at the start of each of its rows: 12 characters, which take about 83px. */
function Time(props: {entry: Entry}) {
    return <Text variant="code-dense" tone="faint" class="w-22 flex-none whitespace-nowrap">{logTime(props.entry.at)}</Text>;
}

/** One row of the console, of any kind. */
export function ConsoleRowView(props: {row: ConsoleRow; open: boolean; onToggle: () => void}) {
    return (
        <Switch>
            <Match when={props.row.kind === RowKind.Request && props.row}>
                {(row) => <RequestRow entry={row().entry} open={props.open} onToggle={props.onToggle}/>}
            </Match>
            <Match when={props.row.kind !== RowKind.Request && props.row}>
                {(row) => (
                    <li class="flex items-baseline gap-2 px-3 py-px">
                        <Time entry={row().entry}/>
                        <LineLabel row={row()}/>
                        <Text as="span" variant="code-dense" tone="muted" select class="min-w-0 flex-1 break-words whitespace-pre-wrap" data-menu={Menu.Text}>
                            {row().text}
                        </Text>
                    </li>
                )}
            </Match>
        </Switch>
    );
}

/** A row of a script's: a line it wrote, or its error. */
type LineRow = Exclude<ConsoleRow, {kind: RowKind.Request}>;

/** What wrote a line, and how: "log Before", "warn Tests", "error Tests". A script's error reads as an error line. */
function LineLabel(props: {row: LineRow}) {
    const level = () => (props.row.kind === RowKind.Log ? props.row.level : Level.LevelError);
    return (
        <>
            <Text variant="code-dense" tone={LEVEL_TONES[level()] ?? 'faint'} class="w-10 flex-none">{level()}</Text>
            <Text variant="code-dense" tone="faint" class="w-12 flex-none">{props.row.script}</Text>
        </>
    );
}

/** A send: its method and address, then how it went. One that came back opens to show what went each way. */
function RequestRow(props: {entry: Entry; open: boolean; onToggle: () => void}) {
    const response = () => props.entry.response;
    const hops = () => response().hops ?? [];
    const summary = () => (
        <>
            <MethodTag method={props.entry.method as Method} width="sm" dense/>
            <Text variant="code-dense" select class="min-w-0 flex-1 truncate">{props.entry.url}</Text>
        </>
    );

    return (
        <li class="flex flex-col" data-menu={Menu.Console} data-target={String(props.entry.id)}>
            <div class="flex h-4.5 items-center gap-2 px-3">
                <Time entry={props.entry}/>
                <Show
                    when={hops().length}
                    // nothing came back, so there is nothing to open: room for the caret keeps the columns in line
                    fallback={<span class="flex min-w-0 flex-1 items-center gap-2 pl-4">{summary()}</span>}
                >
                    <Disclosure open={props.open} controls={detailId(props.entry)} onToggle={props.onToggle} class="flex-1">
                        <span class="flex min-w-0 flex-1 items-center gap-2">{summary()}</span>
                    </Disclosure>
                </Show>
                <TestsChip entry={props.entry}/>
                <Show
                    when={response().failure}
                    fallback={
                        <>
                            <Text variant="code-dense" tone={statusVariant(response().status)} class="flex-none">{response().line}</Text>
                            <Text variant="code-dense" tone="muted" class="w-16 flex-none text-right">{formatTime(response().duration)}</Text>
                            <Text variant="code-dense" tone="muted" class="w-16 flex-none text-right">{formatSize(response().size)}</Text>
                        </>
                    }
                >
                    {(failure) => <Text variant="code-dense" tone="danger" class="flex-none">{failure().title}</Text>}
                </Show>
            </div>
            <Show when={response().failure}>
                {(failure) => (
                    <Text as="p" variant="small" tone="danger" select class="break-words pr-3 pl-31" data-menu={Menu.Text}>
                        {failure().message}
                    </Text>
                )}
            </Show>
            <Show when={props.open && hops().length}>
                <EntryDetail entry={props.entry}/>
            </Show>
        </li>
    );
}

/** How a send's tests went, such as "3/4", tinted as the response's Tests tab is; nothing if none ran. */
function TestsChip(props: {entry: Entry}) {
    const count = () => countTests(props.entry.results);
    return (
        <Show when={count().total}>
            <CountChip count={countText(count())} status={testsStatus(count(), !!props.entry.testsError)}/>
        </Show>
    );
}

/** Each request that went on the wire, and its answer, as HTTP text. */
function EntryDetail(props: {entry: Entry}) {
    const texts = () => hopTexts(props.entry);
    const last = (i: number) => i === texts().length - 1;

    return (
        <div id={detailId(props.entry)} class="flex flex-col gap-2 pt-1 pr-3 pb-2 pl-31">
            <For each={texts()}>
                {(text, i) => (
                    <div class="flex flex-col gap-1">
                        <Show when={texts().length > 1}>
                            <Text variant="label" tone="muted">{`Request ${i() + 1} of ${texts().length}`}</Text>
                        </Show>
                        <Block title="Request" text={text.request}/>
                        <Show when={i() === 0 && isCut(props.entry.body, props.entry.bodySize)}>
                            <Note>{cutNote(byteLength(props.entry.body), props.entry.bodySize)}</Note>
                        </Show>
                        <Block title="Response" text={text.response}/>
                        <Show when={last(i())}>
                            <ResponseNote entry={props.entry}/>
                        </Show>
                    </div>
                )}
            </For>
        </div>
    );
}

/** Why the body under the response is not all of it, if it is not. */
function ResponseNote(props: {entry: Entry}) {
    const response = () => props.entry.response;
    return (
        <Switch>
            <Match when={response().kind !== Kind.KindText && response().size}>
                <Note>{`The body is not text (${formatSize(response().size)}), so it is not shown here. The response pane shows it.`}</Note>
            </Match>
            <Match when={response().shown < response().size}>
                <Note>{cutNote(response().shown, response().size)}</Note>
            </Match>
        </Switch>
    );
}

/** A titled box of text a developer would read and copy. */
function Block(props: {title: string; text: string}) {
    return (
        <div class="flex flex-col gap-0.5">
            <Text variant="label" tone="muted">{props.title}</Text>
            <Card as="pre" surface="field" class="overflow-x-auto px-2 py-1" data-menu={Menu.Text}>
                <Text variant="code-sm" select class="break-words whitespace-pre-wrap">{props.text}</Text>
            </Card>
        </div>
    );
}

function Note(props: {children: string}) {
    return <Text as="p" variant="small" tone="faint">{props.children}</Text>;
}
