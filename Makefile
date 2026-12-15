.DEFAULT_GOAL := check

MODULE := $(shell go list -m)

PG_PW = $(shell grep '^POSTGRES_PASSWORD=' .env 2>/dev/null | cut -d= -f2-)
PG_IP = $(shell docker inspect artex-postgres-1 --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' 2>/dev/null)
PGENV = ARTEX_PG_HOST=$(PG_IP) ARTEX_PG_PORT=5432 ARTEX_PG_USER=artex ARTEX_PG_PASSWORD='$(PG_PW)' ARTEX_PG_DBNAME=artex ARTEX_PG_SSLMODE=disable

.PHONY: ci check-agents handoff-packages check-handoff-packages check-handoff-base check-dsn check-tests check bootstrap agent print-pg-env

handoff-packages:
	@go list ./... | sed 's#^$(MODULE)/##' | sort | while IFS= read -r p; do \
		case "$$p" in \
			data/*) printf '%s  # perms: runtime dirs and 0600 blobs\n' "$$p" ;; \
			*) printf '%s\n' "$$p" ;; \
		esac; \
	done

ci:
	@sha=$$(git rev-parse HEAD); \
	gh workflow run ci.yml --repo asgolf2005/ARTEX --ref main; \
	for i in 1 2 3 4 5 6; do \
	  sleep 5; \
	  out=$$(gh run list --repo asgolf2005/ARTEX --workflow ci.yml --commit "$$sha" --limit 1 \
	    --json headSha,status --jq '.[] | "\(.headSha[0:8]) \(.status)"'); \
	  [ -n "$$out" ] && { echo "$$out"; exit 0; }; \
	done; \
	echo "no run for $$sha — dispatch landed on a different sha"; exit 1

check-agents:
	@test -f AGENTS.md || { echo "AGENTS.md missing"; exit 1; }
	@grep -q '§21' AGENTS.md && grep -qE '^#+ 21' HANDOFF.md || { echo "AGENTS.md/HANDOFF §21 out of sync"; exit 1; }
	@grep -q '§22' AGENTS.md && grep -qE '^#+ 22' HANDOFF.md || { echo "AGENTS.md/HANDOFF §22 out of sync"; exit 1; }
	@test -x scripts/verify.sh || { echo "scripts/verify.sh missing or not executable"; exit 1; }
	@make -n agent >/dev/null && make -n print-pg-env >/dev/null || { echo "make agent/print-pg-env broken"; exit 1; }

check-handoff-packages:
	@blk=$$(mktemp); live=$$(mktemp); \
	sed -n '/<!-- packages:begin -->/,/<!-- packages:end -->/p' HANDOFF.md | sed '1d;$$d' | sed 's/[[:space:]]*#.*//' | sort > $$blk; \
	go list ./... | sed 's#^$(MODULE)/##' | sort > $$live; \
	if ! diff -u $$blk $$live; then rm -f $$blk $$live; echo "HANDOFF package block is stale; run make handoff-packages"; exit 1; fi; \
	rm -f $$blk $$live

check-dsn:
	@test -n "$(PG_IP)" || { echo "cannot resolve postgres; is it up?"; exit 1; }
	$(PGENV) go test ./agent/ ./db/ ./server/ -run TestPGDSNRequired -count=1

check-tests: check-dsn
	@start=$$(date +%s); \
	 ARTEX_TEST_POOL=1 $(PGENV) go test ./db/ -count=1 -timeout 900s -parallel 4; rc=$$?; \
	 end=$$(date +%s); elapsed=$$((end-start)); echo "db elapsed=$${elapsed}s"; \
	 if [ $$rc -ne 0 ]; then exit $$rc; fi; \
	 if [ $$elapsed -lt 60 ]; then echo "db suite finished in $${elapsed}s (<60s): a skip or cache hit cannot pass"; exit 1; fi; \
	 ARTEX_TEST_POOL=1 $(PGENV) go test ./agent/ ./server/ -count=1 -timeout 6000s -parallel 8

check-handoff-base:
	@test -f HANDOFF.md || { echo "HANDOFF.md missing"; exit 1; }
	@n=$$(sed -n '/^# Resume/,/^# 1\./p' HANDOFF.md | grep -oE '[0-9a-f]{7,40}' | grep -E '[a-f]' | wc -l); \
	 test "$$n" -eq 1 || { echo "resume block has $$n sha tokens; only the work base may be hardcoded"; exit 1; }
	@base=$$(sed -n 's/.*Work base \([0-9a-f]\{7,40\}\).*/\1/p' HANDOFF.md | head -1); \
	 test -n "$$base" || { echo "no work base stated"; exit 1; }; \
	 git merge-base --is-ancestor "$$base" HEAD || \
	   { echo "work base $$base is not an ancestor of HEAD"; exit 1; }; \
	 echo "base ok"

print-pg-env:
	@echo "export ARTEX_PG_HOST=$(PG_IP) ARTEX_PG_PORT=5432 ARTEX_PG_USER=artex ARTEX_PG_PASSWORD='$(PG_PW)' ARTEX_PG_DBNAME=artex ARTEX_PG_SSLMODE=disable"

agent:
	@echo "HEAD: $$(git rev-parse --short HEAD) origin: $$(git rev-parse --short origin/main)"
	@echo "compose: docker-compose.yml + compose.override.yml + docker-compose.egress.yml"
	@echo "gate: ./scripts/verify.sh (make check is weaker; TestMains supply a key)"
	@echo "PG: $${ARTEX_PG_HOST:-unset} db=$${ARTEX_PG_DBNAME:-unset} (eval \$$(make print-pg-env))"
	@echo "key: $$(ls -l keys/secret.key 2>/dev/null | awk '{print $$1}') (0600 by design)"
	@echo "guard rules: $$(docker exec artex-egress-guard-1 iptables -S DOCKER-USER 2>/dev/null | grep -c ARTEX-EGRESS)"
	@docker exec artex-postgres-1 psql -U artex -d artex -Atc "select 'ledger='||coalesce(max(version::int),0) from schema_migrations" 2>/dev/null || true
	@echo "dbs: artex artex_db artex_server artex_agent artex2_agent artex2_server artex_absent_probe (artex2 has no rsi_lessons)"

check: check-agents check-handoff-packages check-handoff-base check-dsn check-tests

bootstrap:
	sudo chown -R $$USER data && chmod -R u+rwX data
