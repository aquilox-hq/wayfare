# Privacy policy

Wayfare is a desktop app for sending and testing API requests, made by Amit Chaudhary. This policy covers the app and its command line tool, `wayfare-cli`. It says what they keep, what they send, and to whom. It does not cover the website.

Last updated: 28 December 2026.

**In short:** Wayfare has no account, no ads and no tracking. Your work stays on your computer, and we never receive it. The app contacts the servers you send requests to, and GitHub for updates, themes and `wayfare-cli`.

- [What we collect](#what-we-collect)
- [What stays on your computer](#what-stays-on-your-computer)
- [What leaves your computer](#what-leaves-your-computer)
- [AI agents](#ai-agents)
- [Delete your data](#delete-your-data)
- [Changes and questions](#changes-and-questions)

## What we collect

Nothing about you or your work. The app has no usage statistics and sends no crash reports, and we have no server that it reports to.

The files of a release are on GitHub, which shows how often each one was downloaded. That is a number, with nothing about who downloaded it.

## What stays on your computer

Wayfare keeps your work in a `wayfare` folder. [Your data](../README.md#your-data) says where it is on each system.

| What | What it holds |
|---|---|
| Collections | your saved requests, as you wrote them |
| Environments | your variables; the values marked as Secret are encrypted, and the others are plain text |
| Typed secrets | tokens, passwords and keys typed in a saved request, encrypted, apart from its file |
| History | the newest 200 requests sent from each collection, with their status and time, but not the responses |
| Runs | a summary of the newest 50 runs of each collection: names, status, times and test results |
| Agent changes | the newest 200 changes by AI agents, with copies of the files as they were, so that you can undo them |
| Settings | your choices, the tabs you had open, installed themes, who last modified each request, and the setup of the MCP server, its keys encrypted |

History leaves out typed tokens and passwords, and the values of headers, parameters and form fields whose names say that they are secret, such as `Authorization`. It keeps the text of a body as you typed it, so a secret written there is kept too. A run can keep the message of a failed test, which may quote a response.

The key that encrypts is a file in the same folder. So encryption protects a file that you share or copy alone, not one from a person or program that can read the whole folder.

Some things are never kept for long:

- **Responses** are in a private temporary folder while a tab shows them. It is deleted when Wayfare closes or, after a crash, at a later start once it is a day old.
- **Cookies and the console** are in memory only, and gone when Wayfare closes. The console shows requests as they were sent, secrets included.

Your system's web view, which draws the window, may keep a cache of its own.

## What leaves your computer

**Your requests** go from your computer straight to the servers you choose, never through us. Each server sees your IP address and what you send, and its own privacy policy applies. Unless you set another, the `User-Agent` header says `Wayfare`. When you preview a response that is a web page, its styles, pictures and fonts are loaded from the server that answered. Pictures on other servers are loaded only if you press Show images.

**GitHub** has the app's own files. Wayfare contacts it for these:

| When | What is asked for |
|---|---|
| 5 seconds after Wayfare starts, then once a day | whether there is a new version |
| You press Check for updates, or change the update channel | the same |
| You download an update, or install `wayfare-cli` | that file |
| You open Settings → Extensions, or install a theme | the list of extensions, and the theme's files and pictures |

GitHub sees your IP address, as any website does. The check for a new version can also tell it your version of Wayfare, your system and your processor type. None of these requests holds anything from your work. GitHub handles what it receives under its own [privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).

To stop the automatic check, turn off **Check for updates automatically** in Settings → About. The Flatpak never checks, as Flatpak updates it.

**A theme from a file** can name an icon on another server. Wayfare downloads it from there once, as you install the theme.

**Links**, such as Website in Settings → About, open in your browser.

`wayfare-cli` contacts only the servers that your collection's requests lead to. It never looks for updates.

## AI agents

An AI agent can use Wayfare only after you enable the MCP server and turn it on. Only programs on your own computer can connect to it, and only with a key.

**What an agent reads can leave your computer.** It can read your saved requests, variables that are not Secret, history, and the responses to what it sends. The company that runs the agent may receive all of that, under its own privacy policy. Wayfare hides the secrets it knows, but it cannot know every one. [Agent safety](agent-safety.md) says what an agent can and cannot do.

## Delete your data

- **One thing:** delete a request, folder, collection or environment in the app. A collection's history and runs go with it.
- **History and runs:** press Clear history in the sidebar's History, or in Test history.
- **Everything:** close Wayfare and delete its `wayfare` folder. Removing the app alone leaves that folder.

If an agent changed something that you then delete, its copy stays in the `agent-changes` folder, until 200 newer changes replace it or you delete that folder.

As we hold no data about you, there is nothing for us to send you, correct or delete.

## Changes and questions

If Wayfare starts to keep or send something new, this page changes with it. Its [history on GitHub](https://github.com/aquilox-hq/wayfare/commits/main/docs/privacy.md) shows every change.

For a question, [open an issue](https://github.com/aquilox-hq/wayfare/issues). Issues are public, so leave out anything private.
