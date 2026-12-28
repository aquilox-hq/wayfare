import {createMemo, createSignal, For, Show} from "solid-js";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import {currentCollection} from "../collections/collections";
import {Button, EmptyState, ErrorText, Icon, IconName, ListRowButton, Loading, type Method, MethodTag, statusText, Text, textLook} from "../design-system";
import {openDialog} from "../dialogs/dialogs";
import {deleteEntry, entries, historyError, historyLoading} from "./history";
import {dayOf, formatTime, statusVariant} from "../lib/format";
import {urlPath} from "../lib/url";
import {Menu} from "../shell/menus";
import {isDeleteKey} from "../shell/shortcuts";
import {active, entryKey, openEntry} from "../request/store";
import {FoldGroup} from "../collections/FoldGroup";
import {RunHistory} from "../runner/RunHistory";

const FAILED = 'Failed';

const details = (entry: Entry) => [
    entry.request.url,
    new Date(entry.at).toLocaleString() + (entry.status ? `, ${formatTime(entry.duration)}` : ''),
    entry.bodyLeftOut ? 'The body was too large to keep.' : '',
].filter(Boolean).join('\n');

function HistoryRow(props: {entry: Entry}) {
    return (
        <ListRowButton
            size="row"
            mark="current"
            class="flex items-center gap-2"
            data-menu={Menu.History}
            data-target={props.entry.id}
            aria-current={active().entry === entryKey(props.entry) ? 'true' : 'false'}
            aria-keyshortcuts="Delete"
            title={details(props.entry)}
            onClick={() => openEntry(props.entry)}
            onKeyDown={(e) => {
                if (!isDeleteKey(e)) return;
                e.preventDefault();
                deleteEntry(props.entry.id);
            }}
        >
            <MethodTag method={props.entry.request.method as Method} width="sm"/>
            <Text variant="code-sm" class="min-w-0 flex-1 truncate">{urlPath(props.entry.request.url)}</Text>
            <span class={['flex-none', textLook('code-sm'), statusText[props.entry.status ? statusVariant(props.entry.status) : 'danger']]}>
                {props.entry.status || FAILED}
            </span>
        </ListRowButton>
    );
}

export function HistoryList(props: {query: string}) {
    const [runs, setRuns] = createSignal(false);
    const query = () => props.query.trim().toLowerCase();
    const days = createMemo(() => {
        const matching = entries().filter((e) => [e.request.url, e.request.method, String(e.status || FAILED)].some((text) => text.toLowerCase().includes(query())));
        // the search finds commands too, so what matches nothing here is left to it
        const found = matching.length ? matching : entries();
        const groups: {day: string; entries: Entry[]}[] = [];
        for (const entry of found) {
            const day = dayOf(entry.at);
            if (groups.at(-1)?.day !== day) groups.push({day, entries: []});
            groups.at(-1)!.entries.push(entry);
        }
        return groups;
    });

    return (
        <>
            {/* the runs are kept apart from the sends, so they are not in the list below */}
            <ListRowButton size="row" class="mb-1 flex items-center gap-2" aria-haspopup="dialog" onClick={() => setRuns(true)}>
                <Icon name={IconName.History} size="sm" quiet/>
                <span class="min-w-0 flex-1 truncate">Runner history</span>
            </ListRowButton>
            <RunHistory open={runs()} collection={currentCollection()} onClose={() => setRuns(false)}/>
            <For each={historyLoading() ? [] : days()} keyed={(group) => group.day}>
                {(group) => (
                    <FoldGroup heading label={group().day}>
                        <For each={group().entries} keyed={(entry) => entry.id}>
                            {(entry) => <HistoryRow entry={entry()}/>}
                        </For>
                    </FoldGroup>
                )}
            </For>
            <Show when={historyLoading()}>
                <Loading class="px-2">Loading history…</Loading>
            </Show>
            <Show when={!days().length && !historyError() && !historyLoading()}>
                <EmptyState class="px-2">Nothing sent yet. Requests you send are listed here.</EmptyState>
            </Show>
            <Show when={historyError()}>
                <ErrorText class="px-2 pt-2">{historyError()}</ErrorText>
            </Show>
            {/* also the way out of a history that cannot be read */}
            <Show when={!historyLoading() && (entries().length || historyError())}>
                <div class="px-2 pt-3">
                    <Button variant="link" regular onClick={() => openDialog({kind: 'clearHistory', collection: currentCollection()})}>
                        Clear history
                    </Button>
                </div>
            </Show>
        </>
    );
}
