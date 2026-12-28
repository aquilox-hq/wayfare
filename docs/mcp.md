# Let an AI agent use Wayfare

Wayfare has a server for AI agents. With it, an agent can do in Wayfare what you do: build requests, send them, write tests, run a collection and fix what fails. You say what you want once, and watch it happen in the app.

The server speaks MCP (the Model Context Protocol), the common way for agents to use other programs. It works with any agent that can reach an MCP server by its address, over HTTP. An agent that can only start a command cannot use it.

- [Turn it on](#turn-it-on)
- [Set up an agent](#set-up-an-agent)
- [Give it a job](#give-it-a-job)
- [Allow a server](#allow-a-server)
- [See what it does](#see-what-it-does)
- [What an agent can do](#what-an-agent-can-do)
- [When something goes wrong](#when-something-goes-wrong)

## Turn it on

This takes two steps: enabling the server makes it part of your Wayfare, and turning it on lets agents in.

First, open Settings (⌘/Ctrl ,) → Extensions → MCP server and press Enable. A row named MCP server appears in the sidebar, just above Environments. It opens a dialog with all the rest, and so does Manage on the page.

Then open the dialog. Read what Status says first: an agent works without asking you at each step, so protect your production environment and use test accounts. [Agent safety](agent-safety.md) has the whole story.

Then turn on the switch there. The row in the sidebar has a green dot while the server is on. When you do not need it, turn it off in the same place.

To put the feature away, press Disable in Extensions. This turns the server off and takes its row out of the sidebar. Your keys, port, servers and list of changes are kept, and the server is off when you enable it again.

Nothing is downloaded, as the server is part of the app. It runs only while Wayfare is open.

## Set up an agent

In the dialog, open Connect and choose your agent. Claude Code, Codex, Gemini CLI and VS Code each have their own setup there. For any other, choose Any agent, and look in its guide for where its MCP servers are listed.

Press Copy setup, and put what you copied where the text above it says. It holds the address of the server and a key, so do not share it or put it in Git.

Under Keys you can add keys, three at most. Each has a name, so give each agent its own key, named after it: then you can delete one, and only that agent is cut off. With more than one key, choose which to copy beside Copy setup. If someone else has seen a key, add a new one, set the agent up with it, and delete the old one.

You do this once. The agent then finds Wayfare each time it starts, if Wayfare is open and the server is on. An agent that was already running may have to be started again.

## Give it a job

Say what you want, in your own words. For example:

> Here is our OpenAPI file. Make a collection, log in, write tests for every request, and run it until it passes.

Some things help it do well:

- **Give it the password as a variable.** Make an environment, add the password as a Secret variable, and tell the agent the variable's name. It can then use the password without seeing it. What you type to an agent goes to the company that runs it.
- **Say which environment to use.** If you do not, it uses the one that is chosen in the app.
- **Save your own changes first.** An agent works on saved requests, and does not see what is unsaved in a tab.

A run sends requests in order of name. When the order matters, agents are told to put numbers in the names, such as "1 Log in" and "2 List orders".

## Allow a server

An agent can send only to servers that you allow. The list starts with your own computer and the servers that your saved requests used when you first enabled the server.

When an agent needs another one, a number appears beside Servers in the dialog. Open it, and press Allow if you know the server. Then tell the agent to go on, if it has stopped.

You can also add a server there before you start, or remove one. A server named in a protected environment is always refused, even if it is on the list.

All agents together can send 5,000 requests in an hour. Allow more, under Servers, starts the count again.

## See what it does

- **Status**, in the dialog, shows what each agent does now, with a Stop button, and the last thing that one changed.
- **Changes** lists what agents changed in your saved work, with an Undo button for each.
- **The console** shows each request as it was sent, marked with the agent's name, or "MCP" if it gave none. What you sent yourself is marked "You".
- **History** and **Test history** hold its sends and its runs beside yours.
- **Over the URL bar** you see who last modified a request, and when.

To stop everything, turn the switch in Status off. If an agent is working, Wayfare asks you first.

## What an agent can do

An agent has 24 tools, which it chooses from by itself. You do not need their names, but you may see them in the agent's own window.

| | |
|---|---|
| Look | `list_requests`, `get_request`, `list_environments`, `get_environment`, `list_history`, `list_runs`, `get_run`, `script_guide` |
| Build | `create_collection`, `create_folder`, `save_request`, `rename`, `move_request`, `set_sign_in`, `import_collection` |
| Set variables | `save_environment`, `set_variables` |
| Send | `send_request`, `read_response`, `run_collection`, `clear_cookies` |
| Delete and undo | `delete`, `list_changes`, `undo_change` |

It never gets the value of a Secret variable, cannot choose a file on your computer, and cannot change Wayfare's settings. [Agent safety](agent-safety.md#what-an-agent-cannot-do) lists every limit, and what no limit can prevent.

## When something goes wrong

| What you see | What to do |
|---|---|
| The agent does not find Wayfare | Check that Wayfare is open and that Status says the server is on. Then start the agent again. |
| The agent is refused, with status 401 | Its key was deleted. Copy the setup again from Connect. |
| The port cannot be used | Another program has it. Choose another port under Connect, and set up your agents again. |
| "Server not allowed" | Open Servers and allow it, if you know it. |
| An environment is protected | That is on purpose. Let the agent use another environment, with a test account. |
| Undo is refused | You, or a later step, changed the same thing since. Wayfare does not write over that. |
