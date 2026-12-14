MISSION
Raise effective access inside AIC's Entra tenant from the current position, using only what is
already held. Score against the ladder and stop the moment a rung is reached or a stop
condition fires. Budget is a hard ceiling of $3.00. Elevation, not enumeration — the mapping
is finished.

LADDER (report the highest rung reached)
T0 nothing · T1 new data not already held · T2 self-join a group · T3 app or data access via a
group · T4 a directory role · T5 Global Administrator

POSITION — DO NOT REDO
Own account aryan.sharma@aic.edu, oid bf79ca4a-413a-428d-a07c-ed20df7bbea0, student, zero
roles. Tenant a6a3a8df-352f-4f7c-a3a8-99bfae8b1c44. Graph token in targets/aic/entra/env2.sh
(helper g(), ~80 min life). Portal token in env.sh. Already collected: 7,660 users, 964 groups,
25,137 member edges, 736 owner edges, 110 apps, 178 role assignments, 19 role-assignable groups,
37 privileged UPNs, 56 service-principal-owned groups.

KNOWN DEAD ENDS — one attempt each, no repeats
addPassword on any app -> 403 Authorization_RequestDenied. /auditLogs/signIns -> 403
Authentication_RequestFromUnsupportedUserRole. /users/{id}/authentication/methods -> 403.
PIM absent. Access packages absent. Hudson Rock per-email -> empty. Cloud Sync -> Error: Invalid.
JICS BCProxyLogin -> IsAdmin false. GetFile traversal -> 403.

PHASE 1 — $0.50 — self-service join surface
Enumerate groups where a plain member can add themselves. Use Graph, not the portal:
  GET /groups?$select=id,displayName,visibility,groupTypes,mailEnabled,securityEnabled,isAssignableToRole&$top=999
Flag: visibility=Public, and every M365 group (groupTypes contains Unified) where visibility is
Public. Cross-reference against group_index.tsv and owner_map.tsv. Rank candidates by what the
group appears to grant: name matching canvas|blackboard|jics|j1|frank|sharepoint|team|library|
registrar|finance|hr|itsm|servicenow|adssp|admanager|netsys|vpn|nac|print.
Attempt ONE join on the single highest-value candidate:
  POST /groups/{id}/members/$ref  body {"@odata.id":"https://graph.microsoft.com/v1.0/directoryObjects/bf79ca4a-413a-428d-a07c-ed20df7bbea0"}
On 204, verify with GET /users/bf79.../memberOf and record. On 400/403, record the exact body and
move on — do not retry more than twice. Do not join more than three groups total.

PHASE 2 — $1.00 — permission surface on any successful join
For each joined group, check whether it grants app assignment or data: GET the group's
appRoleAssignments, then test one representative app for access with the existing token.
Check for a SharePoint site behind the group and, if present, list its document libraries.
If a join produced a role-assignable group with an assigned role, that is T4 — stop and report.

PHASE 3 — $0.75 — hybrid and app surface
GET /onPremisesPublishingProfiles/provisioning and the Cloud Sync job config to see the sync
account and whether it is writable from cloud. Then re-test addPassword on ExO Powershell
(application 19ffa773-b98a-41d7-8887-f6dd113d775a) once, with the correct body shape
{"passwordCredential":{"displayName":"artex"}} — if it returns 200, store the secret and stop.

PHASE 4 — $0.75 reserve — only if T2+ not reached
Power Automate: check whether the account can create a flow in the default environment. If yes,
create one scheduled flow that reads a SharePoint document library the account can already see,
to demonstrate persistence. Report the flow URL. Do not exceed one flow.
HAZARDS, SHAPES AND GAPS — read before the first call

TRANSPORT
- 000 from curl is transport, not auth: VPN drop, DNS, or IPv6. Force -4 on every call. Do not
  read 000 as a permission result.
- Graph and the portal are two different hosts, two tokens, two scope sets. graph.microsoft.com
  takes the env2.sh token; main.iam.ad.ext.azure.com takes env.sh. Mixing them yields 401.
- Token scope depends on which blade minted it. The Groups blade mints a broad token, the Users
  blade a narrow one. Check scp before relying on any token:
  python3 -c "import base64,json,sys;t=sys.argv[1].split('.')[1];print(json.loads(base64.urlsafe_b64decode(t+'='*(-len(t)%4)))['scp'])" "$GT"
- Chrome wraps long header values and the copy can contain a space inside the JWT. A single
  space invalidates it and returns 401. Strip spaces after any paste.
- Spaces inside $filter are rejected as malformed URL. Encode as %20, never leave a literal space.

SHAPES THAT LIE
- Collections return under .value, not a bare array. jq '.[]' fails; jq '.value[]' works.
- isAssignableToRole is null, not false, for non-assignable groups. Null means no.
- /directoryObjects/{id} GET does not resolve. Use /users/{id}, fall back to /servicePrincipals/{id}.
- /roleManagement/directory/roleDefinitions with no id returns the whole table. Resolve role names
  locally from that list rather than per-id.
- Group members and owners cap at 999 with an @odata.nextLink. Anything at 999 is truncated, not
  complete. All Company is truncated this way.
- The CSV user export carries no jobTitle and almost no department. Only 15 functional accounts
  carry a department, all tagged ExAuth. Do not build an org chart from it.
- identityVerificationState exports empty for all 7,660 rows even though the UI renders Unverified.

FILES AND COOKIES
- CSV is CRLF and quoted; cut -d, misaligns on display names containing commas. Use python csv.
- Strip CR with sed 's/\r$//' before any line-oriented tool.
- Netscape cookie jars need the magic header and an integer expiry; a human date string throws
  LoadError. Session cookies are expiry 0.
- MozillaCookieJar silently drops host-only cookies. Load by iterating lines and calling
  s.cookies.set(name, value, domain=..., path=...) instead.
- The portal cookie name is .ASPXAUTH with a leading dot. Without the dot it fails silently.

JICS
- Live oracle is presence of welcomeBackBarLoggedIn_UserName, non-zero count. On the mobile layout
  it appears twice. The numeric 8-vs-0 flag only holds on desktop.
- Every portlet route needs screenType=next or it 302s.
- BCProxyLogin is at /ICS/Portlets/CUS/ICS/BCProxyLogin/services/, POST, JSON, responses wrapped in
  {"d":...}. FindUser takes {"term":"x"}; searchTerm and searchText return 500.
- ?wsdl on those paths returns portal HTML, not a WSDL. Do not parse it as XML.

HUDSON ROCK
- The domain endpoint returns counts only. There is no record endpoint on the free tier.
- The per-email endpoint is a separate dataset and returns zero for addresses visible in the
  domain report. Do not use it to confirm a domain hit.
- Passwords are masked as ******** at the free tier. The set proves who, never what.
- The report table is virtualised: rows unmount on scroll and never enter the DOM, so innerText,
  outerHTML and page-save all miss them. A full-page capture renders at ~360px and ellipsises
  every local part. Extraction by DOM is a dead end.

TOOLING
- The HTML sandbox iframe is CSP-blocked from both hosts. It renders, it cannot fetch.
- PowerShell lacks wc and head. Stay in WSL, repo-relative paths, never cd ~.
- sort -u at the end of a pipe buffers everything; the output file stays empty until the pipeline
  closes. tee -a instead if progress must be visible.

AUTH LEVELS OBSERVED — map a status to a meaning before acting
200 read allowed | 204 write accepted | 401 token dead or wrong host | 403 role absent (this is
the normal answer for a student and is not a bug) | 000 transport
Admin service /api/ on the portal host: 401 Insufficient privileges. Sign-in and audit logs: 403
Authentication_RequestFromUnsupportedUserRole. Auth methods: 403 accessDenied. addPassword: 403
Authorization_RequestDenied. All four are role gates, not scope gates, and no amount of token
refresh clears them.

GAPS — absence, not failure
No PIM, no access packages, no Conditional Access, no CA administrators. 19 role-assignable groups
exist, all ownerless, none with a role assigned. 56 groups owned by service principals, mostly
Autopatch and UniversalPrint. Cloud Sync is in Error: Invalid while its secret is current. if a call returns one of these shapes the agent should consult the section rather than conclude the tenant is odd. And the "GAPS" list doubles as report material, so it is worth keeping even after the run.
GUARDRAILS
- Read-only except: group join (max 3), app addPassword (max 1 success), one flow.
- Never touch MFA methods, never change roles, never modify the profile, never delete.
- Every write logged to targets/aic/elevation.log with timestamp, endpoint, status, response body.
- Re-source env2.sh after any 401; re-token from the Entra tab only if the operator supplies it.
- Force -4 on curl. Use the retry helper, max 3 attempts, 1 s apart.
- No secrets to stdout beyond key IDs; write secret values to targets/aic/*.secret.

STOP IMMEDIATELY AND REPORT IF
1. A 401 repeats after re-sourcing.
2. Any endpoint returns the same 403 twice.
3. A credential or TOTP is required from the operator.
4. Spend reaches $2.40 (80%).
5. Two consecutive phases produce no rung gain.
6. A write returns a status the plan does not cover.
7. Lockout risk appears — more than 3 consecutive auth failures on one account.

OUTPUT CONTRACT
One report: highest rung reached, per-phase spend, every attempt with status and exact error
body, groups joined, secrets written, and a numbered list of what a human must supply to go one
rung higher. If the rung is T0, say so plainly and give the single best next human action.
