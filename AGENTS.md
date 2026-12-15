# Agent rules

Read HANDOFF.md §21 before any compose, DB or data/ command. §22 is what went wrong on 2026-12-15.
State: `make agent`. Gate: `./scripts/verify.sh` before commit. Env: `eval "$(make print-pg-env)"`.

## Green lies here — check before trusting a pass
- `verify.sh` with no PG env used to pass silently. It now fails unless `--no-pg`, and `--no-pg` is a real skip, not a pass. Upstream documents the skip as expected; this is a deliberate divergence.
- `make check` is weaker than `verify.sh`: its TestMains supply their own key, so key breakage hides.
- CI does not run on push to fork main (never has; zero push runs in history). After each push: `make ci`. A local green is unverified until that run exists.
- The egress guard is fail-open. `make agent` prints the rule count; zero means unprotected. One jump rule is correct — the ARTEX-EGRESS chain carries the policy.

## Rules, with the reason attached
- One mechanism per job. `GO_PKGS` and `data/go.mod` did the same job and could diverge. grep first; supersede means delete in the same commit.
- A gate that passes with the mutation present is broken. Fix the gate, not the pass condition. (H2b passed on a file it never touched.)
- stderr non-empty is a failure. Five `matched no packages` warnings sat in gate output for three runs.
- Do not chmod `keys/secret.key`. 0600 is by design and the server rewrites it on restart; tests are self-keying.
- `chmod o+rx data` is folklore. `data/go.mod` is the mechanism.
- `ARTEX_PG_PASSWORD` is removed from the environment at startup by design. Tests that need it must snapshot it.
- Never `docker compose down`. Never edit `server/config.json` or `verify.sh` in the same commit as a fix.
- Ambiguous gate: stop and ask, do not pick the passing reading.
- Commit per phase, not per gate. Five files in one `test:` commit hid a build change beside a fixture cleanup.
