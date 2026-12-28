import {Browser} from "@wailsio/runtime";
import {For, Show} from "solid-js";
import type {JSX} from "@solidjs/web";
import {Button, Code, IconName, Modal, Table, TableCell, TableHeading, TableRow, Text, textLook} from "../design-system";
import {failed} from "../dialogs/dialogs";
import {SCRIPTS_GUIDE} from "../lib/links";

type Entry = [code: string, what: string];

const response: Entry[] = [
    ['wa.response.status', 'The status code, such as 200.'],
    ['wa.response.statusText', 'The words after it, such as "OK".'],
    ['wa.response.headers.get(name)', 'A header\'s value, whatever the case of its name. undefined if there is none.'],
    ['wa.response.cookies.get(name)', 'The value of a cookie the response set. Also has, toObject() and all().'],
    ['wa.response.body', 'The body as text, the whole of it up to 10 MB; reading a longer one fails the script. wa.response.text() gives the same.'],
    ['wa.response.json()', 'The body read as JSON. A test that calls it on anything else fails.'],
    ['wa.response.time', 'Milliseconds from the start until the body was read.'],
    ['wa.response.size', 'The body\'s length in bytes.'],
];

const statusChecks: Entry[] = [
    ['wa.response.to.have.status(200)', 'The status is 200 (or "OK").'],
    ['wa.response.to.be.ok', 'Is 200. Also success (2xx), clientError, serverError, error, redirection, notFound, unauthorized…'],
    ['wa.response.to.have.header("content-type")', 'Has the header; give a second value to check it too.'],
    ['wa.response.to.have.jsonBody("user.id", 1)', 'Has the value at that path in its JSON body.'],
    ['wa.response.to.not.be.error', 'Put .not before a check to expect the opposite.'],
];

const checks: Entry[] = [
    ['wa.expect(x).to.equal(200)', 'Is exactly this value. eql or deep.equal compares contents.'],
    ['wa.expect(user).to.have.property("id")', 'Has the property; give a value to check it, or .nested for "a.b".'],
    ['wa.expect(list).to.have.lengthOf(3)', 'Has this length. above, below, at.least and within work too.'],
    ['wa.expect(text).to.include("ok")', 'A text, an array or an object that holds it.'],
    ['wa.expect(text).to.match(/^ok/)', 'A text that matches a regular expression.'],
    ['wa.expect(x).to.be.a("string")', 'Is of that type: string, number, boolean, array, object, null…'],
    ['wa.expect(x).to.be.oneOf([1, 2])', 'Is one of the values.'],
    ['wa.expect(x).to.be.true', 'Also false, null, undefined, ok, exist and empty.'],
    ['wa.expect(x).to.be.above(1)', 'Is more than; below, within(a, b), at.least and closeTo(n, d) too.'],
    ['wa.expect(o).to.have.all.keys("a", "b")', 'Has exactly these keys; any.keys for some.'],
    ['wa.expect(fn).to.throw()', 'Calling it throws.'],
];

const variables: Entry[] = [
    ['wa.environment', 'The active environment. What is set is saved in its file, so it is there for the next request and after a restart. Needs an environment to be chosen.'],
    ['wa.collectionVariables', 'The collection\'s variables, kept until the app closes. The Environments dialog lists them, and you can edit them there.'],
    ['wa.globals', 'Variables of every collection, kept until the app closes. The Environments dialog lists them, and you can edit them there.'],
    ['wa.variables', 'For this send only, from the Before script to the After script. get and has look in all four, the closest first; set and unset change this one.'],
];

const variableMethods: Entry[] = [
    ['wa.environment.get("token")', 'The value, as text, or undefined if there is none.'],
    ['wa.environment.has("token")', 'true if it is set.'],
    ['wa.environment.set("token", value)', 'Sets it; a number or object is kept as text.'],
    ['wa.environment.unset("token")', 'Removes it.'],
    ['wa.environment.clear()', 'Removes all of that scope\'s variables.'],
    ['wa.environment.toObject()', 'All of them, as an object of names and values.'],
    ['wa.variables.get("token")', 'Looks in all four scopes, this send first, then the environment, the collection and the globals.'],
    ['wa.variables.replaceIn("{{base}}/users")', 'Fills in the {{names}} of a text, leaving those with no value.'],
];

const reading = `// Read a variable in any script
const base = wa.environment.get('baseUrl');
const token = wa.variables.get('token');   // from any scope

wa.test('has a token', () => {
  wa.expect(wa.environment.has('token')).to.be.true;
  wa.expect(wa.environment.get('token')).to.be.a('string');
});

console.log(wa.variables.replaceIn('{{baseUrl}}/users'));`;

const request: Entry[] = [
    ['wa.request.method', 'The method, such as "POST".'],
    ['wa.request.url', 'The address. In the Before script it still has its {{names}}; after, they are filled in. toString(), host, path and query.'],
    ['wa.request.headers.get(name)', 'A header you set on the request. Also has, toObject() and all().'],
    ['wa.request.body.raw', 'The body as text.'],
    ['wa.info.eventName', '"prerequest" before the request, "test" after.'],
];

const quickStart = `wa.test('status is 200', () => {
  wa.expect(wa.response.status).to.equal(200);
});`;

const chaining = `// After response: keep the token for the next request
const login = wa.response.json();
wa.environment.set('token', login.token);

wa.test('logged in', () => {
  wa.response.to.have.status(200);
  wa.expect(login).to.have.property('token').that.is.a('string');
});`;

const before = `// Before request: a value the request can use as {{requestId}}
wa.variables.set('requestId', Date.now());
wa.environment.set('startedAt', new Date().toISOString());`;

const notes = [
    <>Wayfare runs two scripts for a request: one before it is sent, and one on the response. Switch between them above the editor. The results are on the response's Tests tab.</>,
    <>A test passes unless its function throws. A failed check throws, so the first failed check in a test ends that test. <Code code="wa.test.skip(name, fn)"/> lists a test without running it.</>,
    <><Code code="console.log(...)"/> lines are shown under the results, with the variables a script changed.</>,
    <>If the Before script fails, the request is not sent.</>,
    <>A script can only read the request and response and change variables. It has no network and no files, and it is stopped after 5 seconds.</>,
    <>Tests run one after another and cannot wait for anything: promises and <Code code="await"/> are not supported.</>,
    <>The scripts are saved with the request. They are not kept in history.</>,
];

const postman = [
    <>Postman scripts run as they are: <Code code="pm.test"/>, <Code code="pm.expect"/>, <Code code="pm.response"/>, <Code code="pm.request"/>, <Code code="pm.variables"/>, <Code code="pm.environment"/>, <Code code="pm.collectionVariables"/>, <Code code="pm.globals"/> and <Code code="pm.cookies"/> work as in Postman, and share their variables with <Code code="wa"/>.</>,
    <>Not supported: <Code code="pm.sendRequest"/>, <Code code="require()"/> and Postman's libraries, and folder and collection scripts. <Code code="pm.setNextRequest"/> does nothing.</>,
    <>Scripts written with <Code code="wa"/> run only in Wayfare. Use <Code code="pm"/> in a script that must run in Postman too.</>,
    <>The buttons on the Scripts tab import the scripts of a request from a Postman collection, and export this request as one.</>,
];

const openGuide = () => void Browser.OpenURL(SCRIPTS_GUIDE).catch(failed('Could not open the guide'));

const heading = textLook('strong', 'default');

/** Code to use, and what it does: a lined table. */
function EntryTable(props: {headings: [string, string]; rows: Entry[]}) {
    return (
        <Table variant="lined">
            <thead>
                <tr>
                    <TableHeading class="w-[46%]">{props.headings[0]}</TableHeading>
                    <TableHeading>{props.headings[1]}</TableHeading>
                </tr>
            </thead>
            <tbody>
                <For each={props.rows}>
                    {(row) => (
                        <TableRow>
                            <TableCell class="py-2 align-top break-words"><Code code={row[0]}/></TableCell>
                            <TableCell class="py-2 align-top"><Text tone="muted">{row[1]}</Text></TableCell>
                        </TableRow>
                    )}
                </For>
            </tbody>
        </Table>
    );
}

function List(props: {items: JSX.Element[]}) {
    return (
        <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
            <For each={props.items}>{(item) => <li>{item}</li>}</For>
        </Text>
    );
}

/** A short guide to what a script can use. */
export function ScriptGuide(props: {open: boolean; onClose: () => void}) {
    return (
        <Modal title="Writing scripts" icon={IconName.Guide} size="lg" open={props.open} onClose={props.onClose}>
            <Show when={props.open}>
                <div class="flex max-h-[70vh] flex-col gap-6 overflow-y-auto p-4 select-text">
                    <section class="flex flex-col gap-2">
                        <div class="flex items-center justify-between gap-4">
                            <h3 class={heading}>Quick start</h3>
                            <Button variant="link" onClick={openGuide}>Read the guide, with examples</Button>
                        </div>
                        <Text as="p" tone="muted">
                            Everything a script uses is on <Code code="wa"/>. Describe what a good response looks like: each <Code code="wa.test"/> has a name and a function that checks the response.
                        </Text>
                        <Code block code={quickStart}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>The response</h3>
                        <EntryTable headings={['Use', 'What it gives']} rows={response}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Checking the status</h3>
                        <EntryTable headings={['Use', 'It passes when']} rows={statusChecks}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Checking values</h3>
                        <Text as="p" tone="muted">
                            Pass any value to <Code code="wa.expect(...)"/>, then say what it should be. The checks are those of Chai, as Postman has them; the words <Code code="to"/>, <Code code="be"/>, <Code code="have"/>, <Code code="that"/> and <Code code="and"/> only make the line read well. Jest's <Code code="toBe"/>, <Code code="toEqual"/>, <Code code="toContain"/>, <Code code="toMatch"/>, <Code code="toHaveProperty"/>, <Code code="toBeGreaterThan"/> and <Code code="toBeLessThan"/> work too.
                        </Text>
                        <EntryTable headings={['Example', 'It passes when the value']} rows={checks}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Variables</h3>
                        <Text as="p" tone="muted">
                            There are four sets of variables. Each has the same methods, shown below for <Code code="wa.environment"/>. A value is kept as text. A request uses a variable as <Code code="{{name}}"/>.
                        </Text>
                        <EntryTable headings={['Set', 'Where it lives']} rows={variables}/>
                        <EntryTable headings={['Method', 'What it does']} rows={variableMethods}/>
                        <Code block code={reading}/>
                        <Code block code={before}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>The request</h3>
                        <EntryTable headings={['Use', 'What it gives']} rows={request}/>
                        <Text as="p" tone="muted">The same cookies are on <Code code="wa.cookies"/>. A script cannot change the request itself.</Text>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Chaining requests</h3>
                        <Text as="p" tone="muted">Save what one response gives, and use it in the next request as <Code code="{{token}}"/>.</Text>
                        <Code block code={chaining}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Postman scripts</h3>
                        <List items={postman}/>
                    </section>

                    <section class="flex flex-col gap-2">
                        <h3 class={heading}>Good to know</h3>
                        <List items={notes}/>
                    </section>
                </div>
            </Show>
        </Modal>
    );
}
