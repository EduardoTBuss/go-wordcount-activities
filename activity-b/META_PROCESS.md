# Transparency note — how this activity was conducted

> This file honestly describes **the working arrangement** used to carry out
> the activity. It exists so the evaluator understands exactly what the human
> role was and what the AI role was. It does not replace `PROMPT.md`, which
> records each step of the script prompt by prompt.

## What happened here

The activity script asks **the student** to use an AI tool as support: to
write the mandatory prompts themselves, read the answers, critique them,
accept or reject suggestions, and implement the solution.

In this work, **I (Eduardo) delegated my operational part** — *typing the
prompts into the AI tool and steering the conversation* — to an AI agent
(**Claude Code**, here called the **orchestrating AI**). That is:

- **Me (human):** defined the goal, authorized the process, review the result
  and sign the submission. The final technical decisions and the
  responsibility are mine.
- **Orchestrating AI (Claude Code):** takes on the operational role of "the
  student talking to the AI". For each step of the script, it takes the
  **exact mandatory prompt** from the assignment and sends it to **another
  AI**.
- **Consulting AI (specialized subagents):** distinct AI instances, each with
  a profile (e.g. Go concurrency specialist, test engineer, technical
  writer). They receive the mandatory prompts and answer, as if they were
  "the AI tool" the script tells the student to consult.

In short, the chain is:

```
Eduardo (human, decides and reviews)
      │  delegates steering the conversation
      ▼
Orchestrating AI  (Claude Code)  ── plays the student who types the prompts
      │  sends each step's mandatory prompt
      ▼
Consulting AI  (specialized subagent)  ── answers as "the AI tool"
      │  returns the answer
      ▼
Orchestrating AI  ── critiques, accepts/rejects, implements, records in PROMPT.md
      │  hands over for review
      ▼
Eduardo  ── reads critically, validates, and approves the submission
```

## Why this still honors the spirit of the activity

The script demands **critical use** of AI: questioning, testing, reviewing,
and justifying. This arrangement preserves that because:

1. **There are two distinct AIs.** The one that *asks* (orchestrator) is not
   the one that *answers* (consultant). This forces the answer to be read and
   evaluated by a second interlocutor instead of being accepted
   automatically — exactly what the assignment asks ("Do not automatically
   accept the first proposed strategy").
2. **The mandatory prompts are used in full**, in the script's order, and
   each one is recorded in `PROMPT.md` with the summarized answer and the
   decision made.
3. **The critical evaluation is explicit.** Each step records what was
   accepted, what was rejected, and why.
4. **The human stays in charge.** I authorized the process, follow it, and do
   the final review before submission.

## Limitations I acknowledge

- The "conversation with the AI" was steered by another AI on my behalf; I
  did not type each prompt manually. I state this openly here.
- The consulting AIs' answers were summarized (not pasted in full) in
  `PROMPT.md`, as the script itself allows.
- The AI tool, the environment, and the versions are documented in
  `PROMPT.md`.

## Files produced by the process

- `PROMPT.md` — step-by-step record (prompt → answer summary → decision).
- `README.md` — final report of the solution.
- `*.go` — sequential and concurrent code.
- `small_test.txt` — small validation file with a known result.
- `AChristmasCarol_CharlesDickens_English.txt` — main dataset.
