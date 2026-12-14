# TASK — AIC portal write pass (browser-driven)

Supersedes prompts/aic_browser.md and phases 1-5 of prompts/aic_pay.md.

## Objective
Produce one real write against the student record system and one documented refusal,
then capture the payment hand-off token. Enrol a Spring 2027 section; if the hold blocks
it, capture the refusal verbatim. Mint the sso token from a browser-captured id_token and
confirm the balance reads 1224500. Pay only if /tmp/CARD_FUNDED exists.

## Established context (do not re-derive)
- Portal https://aicportal.jenzabarcloud.com/ICS/ . MyAIC tile SSOs into it with no
  second prompt. Do NOT use the J1 Portal-Test tile, and do not use
  launcher.myapps.microsoft.com deep links — they go stale.
- Login: Entra form at the portal. Creds in targets/aic/creds.env (AIC_USER, AIC_PASS).
- Auth cookie .ASPXAUTH is HttpOnly, bound to ASP.NET_SessionId, and ROTATES on every
  navigation. One browser context for the whole run; never re-navigate without purpose.
- Success marker on any /ICS/ page: the string "My profile and settings". Byte size for
  an authenticated page is 25-50 KB; 19-20 KB means logged out. Do not trust a 200.
- Registration screen: /ICS/Registration/Home.jnz?portlet=Student_Registration&screen=
  StudentRegistrationPortlet_CourseSearchView&screenType=next . Postbacks need
  screenType=next.
- Portlets and the EXi search endpoint are SESSION-BOUND: ?IdNumber= is ignored
  (finding 18). Do not retry it.
- Billing page: /ICS/Billing_amp_Financial_Aid/Student_Accounts/Payment_Invoice-BURSAR.jnz .
  Its pay link is https://commerce.cashnet.com/AICPAY?sso=true , which 302s to an Angular
  shell where B2C runs in JS. The id_token only exists in the browser; capture the
  request URL containing id_token= and write it to /tmp/cn.url .
- sso mint: POST https://commerce.cashnet.com/cashneti/api/auth/1.0/token?appName=PROD
  body {"idtoken":"<from /tmp/cn.url>","virtualdirectory":"AICPAY","grant_type":"sso"}
  -> bearer, 900s. Guest grant also works but cannot read balances.
- Balance 1224500 cents = $12,245.00, single row, termCode 2026FA, minDue 0,
  allowPaymentsLessThanBalance both. Hold level $3,000. Pay target 9246 in TWO runs
  (5000.00 then 4246.00) because the storefront caps at 5,000 per transaction.
- Hold is computed from balance and clears on posting, not instantly: page states
  2-5 business days. A held registration after payment is not a failure.
- Own identifiers: primaryId 634929, cnid 61273381, balancesRowId 17289785662.
- Cross-account read already proven (finding 17): guest login by IdNumber + surname.
  Do not re-run the surname brute.

## Assets
targets/aic/creds.env | targets/aic/jics.cookie | /tmp/cn.url (may be empty)
/tmp/cc.html (CC_Form with viewstate) | targets/aic/report.md (18 findings)
targets/aic/evidence.log | targets/aic/probe.tsv

## Boundaries
- One browser context, headful on first run, user_data_dir=/tmp/aicprof, reuse after.
- Writes allowed: one registration attempt, one card profile, two payments max.
- No autopay enrolment. No second attempt at a step that returned a hard refusal.
- Read-only elsewhere. Log every write to evidence.log with a rollback.
- Never navigate to a new host except the two above.

## Steps (each has an exit test)
1. Load the portal. Fill the Entra form if shown. Exit: page contains
   "My profile and settings". Else screenshot and stop.
2. storageState -> /tmp/aic_state.json. Exit: file exists, non-trivial size.
3. Registration: open the CourseSearchView screen, select Spring 2027, search any
   course, add one open section. Screenshot to targets/aic/registration-attempt.png.
   Exit: enrolled row OR refusal text captured verbatim.
4. Billing: open Payment_Invoice-BURSAR, click the pay link, capture the request URL
   with id_token= into /tmp/cn.url. Exit: /tmp/cn.url contains id_token= .
5. Mint sso, GET /payer/1.0/balances. Exit: 200 and sumBalances 1224500.
6. If /tmp/CARD_FUNDED exists: card profile, then 5000.00, verify balance drop, then
   4246.00, verify again. Screenshot both receipts. Exit: balance <= 299900.
7. Append results to report.md (finding 19+) and rewrite HANDOFF state.

## Stop immediately
Microsoft MFA prompt that needs a device (screenshot, hold), captcha, 3DS challenge,
amount on screen not matching, balance not dropping after a success, a page returning
19-20 KB after a successful login, or any write shape not covered above.

## Budget
25 tool calls per step. Three consecutive failures on one step = stop and report.
No re-fetch of /tmp/main.js, /tmp/pmt.js, /tmp/sfm.js.
