# Agent rules

Read HANDOFF.md §21 before any compose, DB or data/ command.
State: `make agent`. Gate: `./scripts/verify.sh` before commit. Env: `eval "$(make print-pg-env)"`.
`make check` is weaker — its TestMains supply their own key.

- Compose set is always: -f docker-compose.yml -f compose.override.yml -f docker-compose.egress.yml
- Egress guard is fail-open. Check: docker exec artex-egress-guard-1 iptables -S DOCKER-USER
- Seven DBs carry rsi_lessons: artex artex_db artex_server artex_agent artex2_agent artex2_server artex_absent_probe. artex2 does not.
- data/ is root-owned runtime state; data/go.mod is the mechanism that makes `go list ./...` skip it. `chmod o+rx data` is folklore.
- keys/secret.key is 0600 by design and rewritten on restart. Tests are self-keying; do not chmod it.
- One mechanism per job. grep before adding. Supersede = delete, same commit.
- stderr non-empty is a failure. A gate that passes with the mutation present is broken.
- Never `docker compose down`. Never edit server/config.json or verify.sh in the same commit as a fix.
- Ambiguous gate: stop and ask, do not pick the passing reading.
