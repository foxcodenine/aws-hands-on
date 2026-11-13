# Prepare handover

Follow this checklist only when I say **“agent prepare handover”** or explicitly ask you to prepare a handover. Do not run it automatically after prompts, steps or at session end. Writing or reviewing this checklist is not a request to run it.

The aim is to let me continue on another computer, session or model without losing context or repeating completed work. Follow `AGENTS.md` for the repo's working rules.

## 1. Check where we are

- Read the current handover and relevant plan section. Compare them with this session's decisions and results.
- Check `git status --short`, `git log --oneline -10` and the relevant diffs. Read changed or untracked files as needed, preserving my work.
- Separate what is written, committed, tested and confirmed deployed. Record anything unknown as unconfirmed; do not guess.

## 2. Update the relevant docs

- Update the tutorial's `docs/handover.md` with the date, current lesson and step, next small action, pending checks and any decisions needed to continue. Include the last confirmed deployment and cleanup status, and any known difference from local source.
- Keep the handover short and current. Replace superseded status and link to the plan, notes or source for details. Keep important caveats that prevent repeating a failure or undoing an agreed choice.
- Check `docs/plan.md` for missing progress or check results. Keep my checks unticked until I confirm them.
- Update `AGENTS.md` only for lasting rules or preferences we have already agreed on. Keep session progress in the handover.
- Check other Markdown files relevant to this session, such as the README, lesson notes and query or dependency records. Fix missing or outdated information from the work we actually did; avoid unrelated rewrites.

## 3. Check the starter prompt

- Make sure `handover-prompt.txt` points to the right rules, handover and plan. Keep current facts in those files rather than copying them into the prompt.
- The prompt should ask the next agent to read the context, check Git, briefly explain the current position and next step, then wait for my instruction.
- Keep orientation limited to reading files and checking Git. Do not ask the next agent to repeat completed checks or start implementation automatically.

## 4. Verify and report

- Run `git diff --check` and check links in the documentation you changed.
- Tell me briefly what you updated, the next step and anything still unconfirmed. Link to `handover-prompt.txt` so I can copy it into the next session.
- List the files I need to commit and push before switching computers, including implementation or test changes as well as docs. Propose a bare commit message, grouping files if separate commits make sense. Uncommitted files will not transfer to another computer through Git.

Preparing a handover authorizes documentation updates and local read-only checks. It does not authorize implementation changes, extra test or build runs, Terraform or AWS commands, or Git commits, pushes or branch creation.
