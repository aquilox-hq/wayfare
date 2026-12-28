# Agent safety

Wayfare has a server for AI agents. With it, an agent can use Wayfare as you do: build requests, send them, run collections and fix what fails. It speaks MCP (the Model Context Protocol), the common way for agents to use other programs.

An agent works without asking you at each step, and it can be misled by a text it reads. So the limits below are in Wayfare itself, not in the agent. Wayfare checks them on every call, and no tool can change them. Only you can.

Turn it on in Settings → Extensions → MCP server. While it is on, it has a row in the sidebar, which opens its dialog: there you see what an agent does, stop it, and copy the setup for a new one.

> Three things that this guide leaves to you are not in the dialog yet: changing the list of servers, allowing more requests in an hour, and undoing a change. Until they are, a server that is not on the list stays refused, the limit ends by itself after an hour, and only an agent can undo.

- [Before you turn it on](#before-you-turn-it-on)
- [What an agent can do](#what-an-agent-can-do)
- [What an agent cannot do](#what-an-agent-cannot-do)
- [What Wayfare cannot prevent](#what-wayfare-cannot-prevent)
- [If something goes wrong](#if-something-goes-wrong)

## Before you turn it on

1. **Protect production.** In the Environments dialog, turn on Protected for each environment that must not be touched. Agents cannot use it, and cannot send to the servers named in its variables.
2. **Use test accounts.** On a server that you allow, an agent can do all that your sign-in can.
3. **Mark tokens, passwords and keys as Secret.** Wayfare can only hide a value that it knows is a secret.
4. **Read the list of servers.** It starts with `localhost` and the servers that your saved requests use. Remove those that an agent has no business with.

## What an agent can do

| | |
|---|---|
| Look | read your saved requests, environments, history, runs, and the responses to what it sent |
| Build | make and change requests, tests, folders and collections, and import files whose text it has |
| Set variables | make environments, and set variables, secret ones too |
| Send | send requests and run collections, on the servers you allow |
| Delete and undo | delete saved work, and put back what an agent changed |

## What an agent cannot do

### Connect without you

- The server is off until you turn it on.
- Only programs on your own computer can reach it.
- Each call needs a key that Wayfare makes. A new key cuts off every agent that has the old one.
- Web pages are refused, even one that has the key.

### Send where it likes

- An agent sends only to servers on your list. For any other server, it must ask you to allow it.
- Wayfare checks the address that is really used: after variables are filled in, after scripts, at each redirect, and when a token is fetched.
- Protected environments are refused. So are the servers named in them, even if they are on your list.
- Agents can send 5,000 requests in an hour, all together. Then they stop until you allow more.

### Read your secrets

- An agent sees the name of a Secret variable and whether it has a value, never the value. The same goes for a token, password or key that you typed in a request.
- It can mark a variable as Secret, but it cannot take the mark off.
- Known secrets are replaced with `[secret]` in what it is given, also when a server sends one back. Names are not changed, so do not put a secret in the name of a request, folder or variable.
- If it moves a request to another server, a secret that you typed there is removed from the request.

### Lose your work

- Before an agent changes or deletes something saved, Wayfare keeps a copy. If the copy cannot be made, nothing is changed.
- The newest 200 changes can be undone. A deleted collection comes back with its history and runs.
- Undo never writes over something that you changed later. It says so and stops. In an environment, that is each variable by itself: a token that a login saved later does not stop you from undoing another variable.
- If you save a request while an agent works on it, the agent's change is refused.
- Over the URL bar you see who last modified a request, and when.

Variables that belong to a collection, or to all collections, last only until Wayfare closes. A change to those cannot be undone.

### Use your computer

- An agent cannot name a file to send or to import. A request in which you chose a file yourself can still be sent with it.
- It cannot change Wayfare's settings, install anything, or protect or unprotect an environment.
- Scripts have no network and no files, and stop after 5 seconds.

## What Wayfare cannot prevent

- **Harm on a server that you allow.** If an agent sends a `DELETE` there, the server does it. Undo is for your saved work, not for what a server did.
- **Responses leave your computer.** The agent reads them, and so does the company that runs it. A response can hold data of your customers, or a new token that Wayfare does not know.
- **A disguised secret.** A script can use a secret, so an agent could write one that changes how it looks, such as backwards. Wayfare would not know it, and the agent could read it.
- **What an agent does elsewhere.** Many agents have a terminal of their own. Nothing here limits that.
- **Another program with the key.** The key is also in the agent's own settings. A program that can read that file can use the server while it is on.

The name of an agent is what the program says of itself. Take it as a label, not as proof.

## If something goes wrong

1. **Stop it.** Turn the server off, in its dialog. That ends every call at once, and a run stops after no more than the request being sent.
2. **See what it did.** The history has the newest 200 requests sent from each collection, and the console shows them as they went, until Wayfare closes.
3. **Change what may have leaked.** If a secret may have been read, make a new one where it came from.
