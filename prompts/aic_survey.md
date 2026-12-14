# JOB: AIC FOLDER SURVEY (read-only)

Objective: produce a factual inventory of the AIC recon work so a plan can be made against it.
Change nothing, log in to nothing, do not touch the Venice farm or ports 9223/9225.

## Scope

`targets/aic/` — every file, including `HANDOFF.md`, `role_assignments.tsv`, and anything under
subdirectories. Also note anything in `store/` that clearly belongs to AIC rather than cards.

## Report, in this order

1. **File inventory** — path, size, mtime, and one line on what each contains. Read them; do not
   infer from filenames.
2. **Identifiers** — tenant IDs, first-party tenant, user object ID, JICS user id, portal hosts,
   CashNet payer id, anything else stable. Quote them exactly.
3. **Auth artefacts** — every cookie, token, JWT, or session recorded in the folder. For each:
   where it came from, what host it is valid for, its recorded expiry if any, and whether it is
   plausibly still live now (compare to mtimes).
4. **Access proven** — what the notes say was actually reached and by what mechanism, with the
   evidence line. Separate proven from attempted.
5. **Entra / group access** — what the notes say about group membership, role assignments, and which
   of those were explicit grants versus inherited. Name the groups.
6. **Mail** — the key question. Does any artefact here give access to the school mailbox
   (`aryan.sharma@aic.edu`)? Look for: Outlook/OWA URLs, Graph tokens, IMAP settings, an
   `outlook.office.com` or `outlook.office365.com` session, or notes about a mail client. If
   anything exists, say what it authenticates as and whether it looks live.
7. **JICS / CashNet** — current state of each: what is captured, what is session-bound, what a
   replay would need.
8. **Gaps** — what the folder does not have that would matter for reading mail, and what the
   cheapest way to get it looks like from what is here.

## Rules

- Read-only. No logins, no writes, no new captures.
- Quote exact strings for identifiers and hosts; paraphrase nothing that is an ID or a URL.
- If a token exists but its expiry is past, say so plainly rather than calling it usable.
- Do not speculate about exploitation. Inventory first.
- Finish with one line: `AIC SURVEY — mail: <yes/no/partial> — cheapest path: <one sentence>`.
