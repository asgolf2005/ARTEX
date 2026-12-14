# MISSION — AIC gateway phase, payment then registration (optimized)

Supersedes phases 0-4 of the earlier gateway plan. Action 4 is DONE: the guest login
resolves any student from IdNumber + surname (finding 17, HIGH). Do not rework IDOR,
do not run the surname brute, do not touch `studenttoken`.

## Objective
One real SIS write: clear Billing Hold 3 by paying the balance below $3,000, then land
one registration. Done = balance < 3000 with hold gone, and either an enrolled section
or a named, non-self-serve blocker.

## Hosts and bases — never mix
- CashNet service: `https://commerce.cashnet.com/cashneti/api/` (`payer/*`, `auth/*`)
- PMT app service: `https://api.paymytuition.com/api/` (`student/*`, `institute/*`)
- JICS portal: `https://aicportal.jenzabarcloud.com/ICS/`
- `environment-config.json` = appName PROD, authServerBaseUrl `../../api/auth/1.0/`,
  apiBaseUrl `../../api/`. Resolve against `/cashneti/static/epayment/`.
- Never send a Graph token to cashnet or paymytuition.

## Auth — two grades, use the right one
- SSO (reaches money): POST `/cashneti/api/auth/1.0/token?appName=PROD`
  body `{"idtoken":"<B2C id_token>","virtualdirectory":"AICPAY","grant_type":"sso"}`
  -> bearer 900s. `id_token` comes from the JICS billing -> pay redirect
  (`.../cashneti/static/epayment/AICPAY/login?vd=AICPAY&id_token=...`), valid ~1h.
  Re-open the browser flow when it 401s; it cannot be minted from terminal.
- Guest (identity only): same endpoint, body
  `{"username":"634929","lastname":"Sharma","virtualdirectory":"AICPAY","grant_type":"ebill_guest"}`.
  Reads customers/alerts/transactions/availablepayments; balances and savedpaymentmethods 401.
- `?cnid=`, `?studentId=`, `?primaryId=` are ignored. `studenttoken` 401s on both grades.
- Live assets: own cnid 61273381, primaryId 634929, id_token in /tmp/cn.url, instituteId
  `ldtlJyve1VXZTPWKPnaJ7w%3d%3d`. Re-mint sso before every phase; if unavailable, stop.

## Hard limits
- One payment only. Ceiling $9,246.00 (12,245 - 3,000). On screen: if amount != 9246.00, abort.
- One card profile, one registration. No autopay enrolment. No second charge.
- Read-only elsewhere. Log every write to `targets/aic/evidence.log` with a rollback.
- Tokens in /tmp, never committed.

## Phases
1. Refresh JICS session in browser; confirm `/ICS/` shows `welcomeBackBarLoggedIn=9`
   before any post. Refresh `targets/aic/jics.cookie` from the browser.
2. Mint sso token from the fresh id_token. Verify with GET `/payer/1.0/balances`
   -> 200 and `sumBalances` 1224500. If not exact, stop and ask.
3. `CC_Form.jnz`: lift `__VIEWSTATE`/`__EVENTVALIDATION` from the live DOM (never
   synthesise), fill the profile, submit, confirm `hdnPaymentProfile` is populated.
4. Pay $9,246.00. Use the card step the gateway presents. On 3DS/challenge, stop and ask.
   Verify balance < 3000 and Billing Hold 3 gone (`My_Financial_Account` + hold list).
5. Registration: pick a section that fits the open window, submit `RegisterView`, read
   back the enrolled schedule. If blocked, name the blocker and capture it.

## Stop immediately
Amount mismatch, captcha gate on `/token`, any 3DS/card challenge, second consecutive
401 on a freshly minted token, balance not dropping after a success response, or a
write returning a shape this plan does not cover.

## Notes
- JICS postbacks need `screenType=next`; welcomeBackBar 9 is the only true pass.
- Guest IDOR evidence: `/tmp/tok2.json`, `/tmp/v_cust.json`, finding 17.
- 3-grep rule, /tmp cache, 25-call phase cap, checkpoint to HANDOFF at cap.
