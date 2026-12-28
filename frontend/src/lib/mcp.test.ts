import {describe, expect, it} from 'vitest';
import type {Activity, Status} from "../../bindings/wayfare/internal/services/agents";
import {agentNames, agentSetups, CutOff, cutOffText, readPort, workingText} from './mcp';

const call = (what: string, on: string, done = 0, total = 0): Activity => ({id: 1, agent: 'Some Agent', what, on, done, total, key: 1});
const run = call('Run a collection', 'Shop', 12, 40);
const status = (active: Activity[], last: {agent: string; at: number; key?: number} = {agent: '', at: 0}) => ({on: true, active, last}) as unknown as Status;

describe('workingText', () => {
    it('says what goes on, a run first', () => {
        expect(workingText([])).toBe('');
        expect(workingText(null)).toBe('');
        expect(workingText([call('Delete', 'Shop/List')])).toBe('Some Agent is working (Delete · Shop/List).');
        expect(workingText([call('List requests', ''), run])).toBe('Some Agent is running Shop (12 of 40 requests sent), and 1 other call is going on.');
        expect(workingText([{...call('List requests', ''), agent: 'an agent'}])).toBe('An agent is working (List requests).');
    });
});

describe('cutOffText', () => {
    it('warns of a run, of another call, and of one just over', () => {
        expect(cutOffText(status([run]), CutOff.TurningOff)).toBe('Some Agent is running Shop (12 of 40 requests sent). Turning it off stops the run. Requests already sent cannot be taken back.');
        expect(cutOffText(status([call('Delete', 'Shop')]), CutOff.DeletedKey)).toBe('Some Agent is working (Delete · Shop). Deleting the key stops that.');
        expect(cutOffText(status([], {agent: 'Some Agent', at: 1000}), CutOff.Port, undefined, 60_999)).toContain('Another port cuts it off');
    });

    it('counts only the agents of a key that is deleted', () => {
        expect(cutOffText(status([run]), CutOff.DeletedKey, 1)).toContain('Deleting the key stops the run.');
        expect(cutOffText(status([run]), CutOff.DeletedKey, 2)).toBe('');
        expect(cutOffText(status([], {agent: 'Some Agent', at: 1000, key: 1}), CutOff.DeletedKey, 2, 2000)).toBe('');
    });

    it('asks nothing when no agent is at work', () => {
        expect(cutOffText(status([]), CutOff.TurningOff, undefined, 5)).toBe('');
        expect(cutOffText(status([], {agent: 'Some Agent', at: 1000}), CutOff.TurningOff, undefined, 61_000)).toBe('');
        // it was turned off a moment ago, so there is nothing left to cut off
        expect(cutOffText({...status([], {agent: 'Some Agent', at: 1000}), on: false}, CutOff.Disabling, undefined, 2000)).toBe('');
    });
});

describe('readPort', () => {
    it('takes only a port that the app may use', () => {
        expect(['1024', ' 27431 ', '65535'].map(readPort)).toEqual([1024, 27431, 65535]);
        for (const text of ['', '80', '65536', '12.5', '1e4', '-2000', 'abc']) expect(readPort(text), text).toBeUndefined();
    });
});

describe('agentSetups', () => {
    it('gives each agent the address and the key', () => {
        for (const name of agentNames) {
            const text = agentSetups[name].text('http://127.0.0.1:1/mcp', 'k');
            expect(text, name).toContain('http://127.0.0.1:1/mcp');
            expect(text, name).toContain('Bearer k');
        }
    });

    it('favours none: the general one is first, and the others go by the alphabet', () => {
        const [first, ...named] = agentNames;
        expect(first).toBe('Any agent');
        expect(named.length).toBeGreaterThan(2);
        expect(named).toEqual(named.toSorted());
    });
});
