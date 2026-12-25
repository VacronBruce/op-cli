---
name: openproject
description: "Runs the `op` CLI for any OpenProject request: show, create, update, comment, link or attach tickets, and manage sprints, releases and backlog. Use when the user mentions a ticket number or OpenProject."
user_invocable: true
---

# OpenProject CLI Skill

Translate natural language requests into `op` CLI commands and execute them.

## Prerequisites
- `op` CLI installed (see install script in repo)
- Config at `~/.oprc` with `url`, `api_key`, `project`, and `sprint` fields
- A `.op-bridge/` folder in the working directory means Claude Code runs in Docker and
  `op` lives on the host: read `references/op-bridge.md` and call
  `bash .op-bridge/op.sh <args>` instead of `op <args>`.

## Writes that notify people

- **Creating a ticket** (`op create`) needs two separate approvals: first the intent
  (what you'll file, where, and why), then the exact final content (subject, type,
  every field and the full description). A plan, "continue" or an earlier instruction
  is not an approval. For bugs, use `/op:file-bug`.
- **Posting or editing a comment**: show the exact text and the ticket, and wait for
  approval before running it. A comment notifies watchers and can't be cleanly
  retracted. Several comments → list them so each can be approved or dropped.
- After `op create`, verify on the board it printed (`op my --author -p <board>`). An
  empty result from another project is not a failed create; re-running it is how
  duplicate tickets happened.

Field updates, links, status moves and closing existing tickets are recoverable and
notify no one new, so they don't need this.

## Sprint gotcha

`op sprint progress`, `op blocked`, `op sprint close` and `op check --sprint` (without
`--sprint-name`) use the open version with the shortest date range that covers today. In
`app` that is the current two-week sprint (`App_YYYY_MM/DD`). Where sprints have no end
date (web) they fall back to the first open version listed, which can be the wrong one.
Check the sprint name they print; when it's wrong, use `op board --sprint="<name>"`,
`op my team --sprint="<name>"` or `op check --sprint --sprint-name="<name>"`.

Sprint names can change form, and an old name then stops resolving. Take the name from
`op sprint list`, where the dates say which sprint is current; don't build it from a date.

## Reference files

Consult these before constructing a command — don't guess flags or values:

- **`references/commands.md`** — full command + flag reference (board, my, create,
  update, link, comment, sprint, release, backlog, check, version) plus global flags
  and the no-project / user-story notes.
- **`references/custom-fields.md`** — valid values for `--component`, `--product`,
  `--tech-area`, `--label`, and `--priority`.

## How to Handle Requests

1. **"create a task/bug"** → `op create task/bug "subject" --flags`
2. **"show board"** → `op board`
3. **"what am I working on?"** → `op my`
3a. **"what did I create / file recently?"** → `op my --author --since=2w`
3b. **"what's on my plate across all projects / everything I own?"** → `op overview` (cross-project dashboard; `--projects`/`--sprints` to resize)
4. **"prep for standup / sprint health"** → invoke /op:sprint-report
5. **"sprint progress"** → `op sprint progress`
6. **"assign X to Y"** → `op update <id> --assignee="Person"`
7. **"move to in progress"** → `op update <id> --status=in-progress`
8. **"attach this screenshot"** → Save image to file, then `op attach <id> /path/to/file` (see Attaching Images below)
9. **"plan next sprint"** → `op backlog` then `op sprint add`
9a. **"prepare / set up next sprint"** → invoke /op:sprint-prepare skill (`--project`, `--tickets`, `--figma`, `--prd`, `--auto`)
9b. **"create a sprint"** → `op sprint create "<name>" --start=YYYY-MM-DD` (`--end` defaults to start+13 days)
9c. **"show high-priority backlog"** → `op backlog --priority p0,p1` (accepts P0–P3 and SEV0–SEV3 values)
9d. **"show backlog bugs"** → `op backlog --type bug` (combine with `--priority` to filter further)
10. **"close sprint / end of sprint"** → `op sprint close` for carryover report; for closing ready tickets → invoke /op:sprint-close skill (`-p`, `--sprint`, `--release`, `--status`, `--auto`)
10a. **"check/assign missing components"** → invoke /op:sprint-triage components (`-p`, `--sprint`, `--dry-run`, `--auto`)
10b. **"dispatch / assign android work / hand out tickets / distribute the sprint"** → invoke /op:sprint-triage assignees (`--component`, `-p`, `--sprint`, `--dry-run`, `--auto`) — balances unassigned tickets across the team roster in `~/.oprc` by current load, bulk-assigns on confirm
11. **"generate report"** → `op sprint progress -v`
11a. **"weekly report / status report / what shipped this week"** → invoke /op:sprint-report --weekly (`-p`... repeatable, `--sprint`, `--component`) — copy-paste weekly block per project (shipped / in progress / blocked / at risk / next)
12. **"is this ticket ready?"** → `op check <id>` (Definition-of-Ready gate: prints a deterministic completeness percent and READY / NEEDS WORK; a FAIL blocks, a WARN is advisory). Teams can tune which checks apply per type via a DoR config file pointed to by `OP_DOR_CONFIG` (see `references/commands.md`).
13. **"check sprint quality"** → `op check --sprint`
14. **"what's the discussion on X?"** → `op comment <id>` (or `op comment list <id>`)
14a. **"history / what changed / who moved it to X / status changes"** → `op activity <id>` (aliases `activities`, `history`; every status and field change plus comments, oldest first). For "what changed in the description" use `op activity <id> --description` (word diff per edit, `[-old-]{+new+}`; `--json` gives full before/after; needs `web_user` in ~/.oprc and the Keychain item `op-cli-web` or `OP_WEB_PASSWORD`; text is whitespace-normalised). There is no `op show --comments`.
15. **"leave a comment"** → show the exact text first (see Writes that notify people), then `op comment <id> "message"`
15a. **"edit/fix my comment"** → `op comment <id>` to find the comment ID, then `op comment <id> "new text" --edit=<comment-id>`
16. **"list sprints"** → `op sprint list`
16a. **"list releases / versions"** → `op release list`
16b. **"create a release / version"** → `op release create "<name>"` (`--status=open|locked|closed`, `--start`, `--end`)
16b-i. **"rename a release / change its dates / reschedule a release"** → `op release update <id-or-name>` (`--name`, `--status`, `--start`, `--end`; identify by numeric ID from `op release list` or exact name; only passed fields change)
16b-ii. **"what's in this release / list a release's tickets / draft release notes"** → `op release show "<name>"` (or the release ID; lists every ticket in any status, Done included, plus the current description and a per-status count)
16b-iii. **"write the release notes / set the release description"** → `op release update "<name>" --description="<plain text>"` (replaces the whole description; OpenProject shows release descriptions as **plain text**, so don't use Markdown headings or bold). Show the user the draft before writing it.
16c. **"set a ticket's release / assign to a version"** → `op update <id> --release="<name>"`
16d. **"change epic/parent/dates/product/label after creation"** → `op update <id> --epic="<name>"`, `--parent=<id>`, `--start`/`--due` (YYYY-MM-DD), `--product=<p>`, `--label=<l>` (same values as create)
16d-i. **"edit the description / user story"** → `op update <id> --description="<markdown>"` (replaces the whole description), `op update <id> --user-story="<markdown>"` (User Story field, customField36)
16e. **"bulk update / move several tickets at once"** → `op update <id> <id> <id> --<flag>=...` (same change per ID; continues past failures and summarizes)
17. **"what version?"** → `op version` (or `op --version`)
18. **"update op"** → `op upgrade`. When a command fails and stderr ends with
    `op-cli vX is out (this is Y); update with: op upgrade`, the command may be newer
    than this binary: run `op upgrade`, then retry it.
19. **"show blocked items"** → `op blocked` or `op board --status=blocked`
20. **"unestimated backlog"** → `op backlog --unestimated`
21. **"show ticket details"** → `op show <id>`
21a. **"get the ticket web link / browser URL / shareable link"** → `op show <id> --url` (prints only the URL, no API call)
21b. **"several tickets / one field of a ticket"** → `op show <id> <id> ... --brief` (one line each: `#id [status] subject | assignee | sprint | release`) instead of looping `op show` or piping it into grep/head
21c. **"scripting / need exact fields"** → `op show <id> --json` (raw API JSON; pipe to `jq`)
21d. **"call the API directly / something op can't do"** → `op api <path>` (e.g. `op api statuses`), never curl or reading `~/.oprc` for the key. op already retries a read that gets no response (it resends a read after 2 s and 5 s), so don't wrap it in a retry loop
21e. **"find tickets by words in the title"** → `op search --text "<words>"` (`-p <project>` to scope)
22. **"what's the OP number for WP-23 / look up a JIRA ID"** → `op search <jira-id>` (maps the JIRA ID custom field to the OpenProject work package number); use `--field <name>` to search a different custom field (e.g. `op search AR-178 --field key` when tickets were renamed and the key is in a separate field); if the key only appears in historical activity (e.g. a renamed ticket's old key in a journal note), use `op search AR-178 --scan --project <id>` to scan activity journals
23. **"set parent / link tickets"** → `op link <id> --parent=X` (or `--relates-to`, `--blocks`, `--no-parent`)
23a. **"start work on / start a ticket"** → `op start <id>` (creates branch `<project>-<id>-<slug>`, moves it to In Progress, assigns to you; run inside the git repo)
23b. **"what's linked to this ticket / show relations"** → `op show <id>` lists them under "Relations"; `op link <id> --list` prints only those
23c. **"remove a relation / unlink tickets"** → `op unlink <id> --relates-to=X` or `--blocks=X` (the relation ID is resolved for you)
24. **"review as PM"** → invoke /op:ticket-review --pm
25. **"verify as developer"** → invoke /op:ticket-review --dev
26. **"fully review / bot-review a ticket"** → invoke /op:ticket-review (combined PM + Dev, printed; `--post` adds one bot comment)
26a. **"is this done / definition of done / can I close this"** → invoke /op:ticket-review --done (Definition of Done exit gate; reports DONE / NOT DONE, does not change status)
26b. **"refine ticket / fix the AC / improve the user story"** → invoke /op:ticket-refine skill (interactive: talks through weak acceptance criteria and user story one question at a time, then writes the corrected fields back after you confirm)
27. **"what components/products/labels are valid?"** → `op fields` (overview) or `op fields component` (values); statuses are built in: `op api statuses`. **"which projects exist?"** → `op projects`; a wrong `-p` identifier fails with `project "<id>" not found; did you mean …?`
27a. **"download one attachment / a screenshot pasted in a comment"** → `op attach <id> --get=<attachment-id> -o <dir>` (IDs from `op show`, `op attach <id> --list`, or the `[image #ID: …]` markers in `op comment`); saves `<dir>/<attachment-id>-<file name>`
28. **"remove an attachment"** → `op attach <id> --list` to find the attachment ID, then `op attach <id> --remove=<attachment-id>`
29. **"op isn't working / check my config"** → `op setup` (health checklist with fixes); **"new sprint started"** → nothing to do: the sprint commands find it by date (only a `sprint:` line kept in `~/.oprc` needs `op setup --sprint="<name>"`)

For exact flags and field values on any of the above, read `references/commands.md`
and `references/custom-fields.md` first.

## Attaching Images

When the user provides an image (pasted or screenshot) to attach to a ticket:

1. Save the image to a file first (use `/tmp/` or current directory)
2. Then run `op attach <id> /path/to/saved-image.png`

In container mode `op.sh attach` copies the file to the host for you; see
`references/op-bridge.md`.

## Output
Always show the raw CLI output to the user. Summarize if they asked a question rather than a command.
