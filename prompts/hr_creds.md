# Objective
Obtain aic.edu credential pairs from Hudson Rock using the ALREADY AUTHENTICATED browser
profile, and if that path fails, harvest the same from free leak sources. Output
targets/aic/leaked_creds.tsv. Read-only throughout.

# Established context
- Playwright chromium, persistent profile /tmp/aicprof. Export
  LD_LIBRARY_PATH=/tmp/libdeps/usr/lib/x86_64-linux-gnu before node.
- The profile holds a live Auth0 session: cookie `auth0` on auth.hudsonrock.com (valid to
  2026-12-07), `did` device cookie, `cf_clearance` on .hudsonrock.com. Do NOT log in again;
  if a page shows a login form the session is dead, say so and stop.
- App host is cavalier.hudsonrock.com. Public page is www.hudsonrock.com/search/domain/aic.edu.
- api.hudsonrock.com/json/v3 authenticates ONLY via header `api-key`; cookies do not work
  there. GET /my-account is the cheap key validation and returns permissions.visibility,
  which says whether `password` is masked for this tier.
- Signup is not needed; the account exists.

# Ordered tactics, stop at first success
1. Open https://cavalier.hudsonrock.com/ , wait, screenshot. In the page run
   Object.entries(localStorage).filter(([k])=>/token|key|api|auth|jwt/i.test(k))
   and print the result. Same for sessionStorage.
2. If an API key appears anywhere, write it to /tmp/hrkey and validate:
   curl -H "api-key: $(cat /tmp/hrkey)" https://api.hudsonrock.com/json/v3/my-account
   Then run POST /json/v3/search-by-domain with {"domains":["aic.edu"],
   "types":["employees"],"filter_credentials":true,
   "additional_fields":["password_strength","employee_session_cookies"]} and paginate on
   nextCursor. Save raw to targets/aic/hr_raw.json.
3. If no key: drive the UI. Search aic.edu, filter to employees, open a result, read
   username/password/url out of the DOM, screenshot each result page.
4. If the UI is read-only or virtualised: DevTools Network, filter to /json/ or /api/,
   Copy as cURL on a result request, replay it with cookies and the same UA.
5. Fallback sources, no auth, in this order:
   curl -s "https://psbdmp.ws/api/v3/search/aic.edu"
   curl -s "https://leakcheck.io/api/public?check=<address>" for each address found
   curl -s -A 'Mozilla/5.0' "https://haveibeenpwned.com/api/v3/breachedaccount/<address>"
   curl -s "https://ghostproject.fr/search?q=aic.edu"
   GitHub code search for "aic.edu" with password-ish neighbours
   Also check for old corpora naming aic.edu (2020-era Collection #1 / AntiPublic dumps)
   via leakcheck and dehashed public preview pages.

# Output format
targets/aic/leaked_creds.tsv, tab-separated, header:
sourceemailpasswordurldatefamilyconfidence
confidence is high (pair seen verbatim), med (password masked or inferred), low (username only).
Deduplicate on email+password. Print the final table to stdout.

# Boundaries
No signup, no payment, no writes outside targets/aic. Never commit keys; creds.env is
gitignored. One browser context only, reuse /tmp/aicprof.

# Exit criteria
- 5+ aic.edu pairs with passwords -> done, print table.
- Key valid but every password masked -> record usernames, mark partial, stop.
- 25 minutes elapsed or 3 fallback sources exhausted -> write whatever exists, stop.

# Stall / stuck / burn
- 3 tool actions per call, 5 minutes per call, checkpoint after each.
- Same page twice without progress -> screenshot, change tactic.
- Cloudflare interstitial -> wait 8s, one retry, then go to fallback 5.
- 40% of time spent with zero pairs -> abandon Hudson Rock, go straight to fallback 5.
- Report the HTTP code and the first 200 chars of any failing response; never guess why.
