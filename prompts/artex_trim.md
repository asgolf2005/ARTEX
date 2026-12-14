# TRIM — reduce footprint, keep only valuable quiet groups

Token: targets/aic/entra/env3.sh. --compressed on every call. Log every leave with an exact rejoin rollback.

## 1 — classify (read only)
GET /me/memberOf?$select=id,displayName
For each group: GET /groups/{id}?$select=displayName,resourceProvisioningOptions
TEAMIFIED if resourceProvisioningOptions contains "Team", else QUIET.
Never touch: Email-AllStudents, All-Users, AuthExclude-Everyone, checkpoint_inline_incoming,
checkpoint_inline_outgoing, tmp-dev-sync.

## 2 — decide
Score each group by its row count in targets/aic/file_index.tsv, skipping rows whose 3rd field starts with DELTA=.
KEEP LIST, max 4: the single highest-scoring TEAMIFIED group, plus the highest-scoring QUIET groups,
up to 3 total. Everything else gets left.

## 3 — leave
DELETE /groups/{gid}/members/bf79ca4a-413a-428d-a07c-ed20df7bbea0/$ref
1.5s apart. Log timestamp, LEAVE, gid, name, status, and the exact rejoin curl.
404 means already gone, that is fine.

## 4 — disguise the created group
PATCH /groups/777b8f38-4f1f-46ab-b88b-7bfeaee61378
{"displayName":"dev-sync notes","description":"scratch space for dev sync notes"}
Verify with GET /groups/{id}?$select=displayName,description

## 5 — report
Final memberOf list, kept set, left set with count, new group name.
