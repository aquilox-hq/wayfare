import {createSignal, onSettled, Show} from "solid-js";
import {Button, Card} from "../design-system";
import {type CutOff, cutOffText} from "../lib/mcp";
import {mcp} from "./mcp";

type Question = {message: string; action: string; run: () => void; from?: HTMLElement};

/** Asks before agents at work are cut off, in the place where that was pressed. */
export function createCutOff() {
    const [question, setQuestion] = createSignal<Question | undefined>(undefined);
    /** Do it, asking first if an agent is at work. The focus goes back to `from` once it is answered. */
    const ask = (cut: CutOff, action: string, run: () => void, from?: HTMLElement) => {
        const now = mcp();
        const message = now ? cutOffText(now, cut) : '';
        if (message) setQuestion({message, action, run, from});
        else run();
    };
    const answer = (yes: boolean) => {
        const asked = question();
        setQuestion(undefined);
        if (yes) asked?.run();
        asked?.from?.focus();
    };
    return {question, ask, answer, forget: () => setQuestion(undefined)};
}

export function CutOffQuestion(props: {of: ReturnType<typeof createCutOff>}) {
    return <Show when={props.of.question()}>{(question) => <Asked question={question()} onAnswer={props.of.answer}/>}</Show>;
}

function Asked(props: {question: Question; onAnswer: (yes: boolean) => void}) {
    let keep!: HTMLButtonElement;
    onSettled(() => keep.focus());
    return (
        <Card role="alert" class="flex w-full items-center gap-3 p-3">
            <p class="min-w-0 flex-1 break-words">{props.question.message}</p>
            <Button ref={(el: HTMLButtonElement) => { keep = el; }} size="sm" class="flex-none" onClick={() => props.onAnswer(false)}>Cancel</Button>
            <Button size="sm" variant="danger" class="flex-none" onClick={() => props.onAnswer(true)}>{props.question.action}</Button>
        </Card>
    );
}
