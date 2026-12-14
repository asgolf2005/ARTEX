# MISSION — AIC Entra elevation, phases 1-2 only

## Objective
Leave the account (aryan.sharma@aic.edu, oid bf79ca4a-413a-428d-a07c-ed20df7bbea0,
tenant a6a3a8df-352f-4f7c-a3a8-99bfae8b1c44) holding access it does not have today.
Today: 0 directory roles, read-only Graph via a borrowed portal bearer.

This is a live operation, not a capability sweep. Probing an endpoint and moving on
is not progress. A write that lands is progress. If the account ends the run exactly
as capable as it started, the run failed regardless of how much was enumerated.

## Ceiling
Phases 1 and 2. Do not begin Phase 3. When Phase 2's last step resolves either way,
stop, write the log, and hand back.

## Credential
Bearer in targets/aic/entra/env2.sh. `source` it, call Graph as:
  curl -4 -s -H "Authorization: Bearer $GT" -H "Accept-Encoding: gzip, deflate" "..."
It is a copy of the portal's Groups-blade token, not a cookie jar, and you cannot
re-mint it. On 401: stop immediately and report that the operator must re-mint.

## Stealth
- Every write is an audit record. Total mutation budget for the whole run: 4. Count them aloud in the log.
- Single-object operations only. No bulk, no recursive, no -all.
- Append, never modify. Add a member, add an owner, add a secret. Do not reset a
  password, do not remove anything, do not change existing config.
- Never touch All Company, NetSys, or any GA-owned or service-principal-owned group.
- Do not alter the nine stale service accounts in this run.
- 1-3s jitter between calls. Serial only on write phases.
- Never echo the raw token or a secret into the log. chmod 600 any file holding one.
- Log a one-line exact rollback for every mutation that lands.

## Phase 1 — establish whether any write path is open
Pick the least conspicuous eligible group from targets/aic/exportGroups.csv: groupType
Unified, mailEnabled true, not role-assignable, already has members, not GA-owned.
1a. POST /groups/{id}/members/$ref  body {"@odata.id":"https://graph.microsoft.com/v1.0/directoryObjects/bf79ca4a-413a-428d-a07c-ed20df7bbea0"}
1b. Read back GET /groups/{id}/members?$select=id and confirm the oid appears.
1c. If 1a 403s, retry the same shape once against a different candidate before concluding.
1d. Then POST /groups/{id}/owners/$ref on AIC_IT_J1_REPORTING_ROLE (ownerless, role-assignable).
Owner-add is a different permission path and may behave differently from member-add.
Record status for each. Do not proceed on the strength of a 403 alone — note it and continue.

## Phase 2 — application credential path
App eb784f8e-d7fd-4666-8dc5-003493986dfc, SP 147fd560-0bbc-449e-a153-fc49abc54402.
It reaches GA through the Exchange role group, holds an expired secret, and has no owner.
2a. POST /applications/{appObjectId}/addPassword body {"passwordCredential":{"displayName":"artex"}}
2b. On success store the secret to targets/aic/entra/exo.env, chmod 600, and mint a
    client_credentials token for scope https://graph.microsoft.com/.default.
2c. Prove the role actually transferred: with the app token, GET /directoryRoles and
    confirm the app principal carries a GA-bearing role, then attempt ONE write as the
    app (member-add to a throwaway group) to show the role is live, not just readable.
2d. Record the credential's expiry so the operator knows the window.

## Stop conditions
401 twice -> stop, report re-mint needed. 403 on all of 1a/1c/1d and 2a -> stop,
conclude write is fully gated, do not spend the rest. Anything ambiguous -> stop and ask.
Hard cap $1.50 for the two phases.
