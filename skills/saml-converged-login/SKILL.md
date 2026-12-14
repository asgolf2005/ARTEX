---
name: saml-converged-login
description: Complete a JavaScript-driven SAML / converged ("BssoInterrupt", AADSTS50168) login with the browser tool and land the session for HTTP probes.
---

# Converged login with the `browser` tool

The target's IdP converged login (`login.microsoftonline.com`, `/common/oauth2/authorize`
with a SAML `samlp:AuthnRequest`) returns an interrupt page when cookies are absent; it
needs JavaScript, so `curl` alone cannot finish it. Use the `browser` tool, which runs a
real headless Chromium in the worker through the task proxy.

## Steps

1. Open the SSO entry so the SP redirects to the IdP, or open the IdP URL directly:
   `open "https://login.microsoftonline.com/<tenant>/saml2?SAMLRequest=..."`
2. Inspect the page: `snapshot` (or `find "Sign in"`).
3. Fill the username and submit: `fill #i0116 "user@domain"`, then `press Enter`.
4. Wait for the password page, fill and submit: `fill #i0118 "<password>"`, then `press Enter`.
5. Wait for the form to auto-POST back to the SP (`ACS.aspx`); `snapshot` until the page
   is the authenticated app, not an error. If a "Stay signed in?" / KMSI prompt appears,
   press Enter or click "Yes".
6. Persist the session in the task directory while the tab is still open:
   - `state-save /workspace/sso.jar`
   - `--raw cookie-list > /workspace/cookies.tsv`
7. Copy the `ASP.NET_SessionId` / `.ASPXAUTH` values from `cookies.tsv` into a curl
   cookie header for the authenticated reads (`My_Grade_Report`, `My_Course_History`,
   `My_Financial_Account`).
8. `close` when done.

## Notes

- The tool exports `HTTPS_PROXY` from the worker to Chromium and accepts the capture
  proxy's re-signed certificate, so leave proxy/cert handling to it.
- Credentials come from the task's `creds.env`; never echo the password into a fact.
- Ampersands in URLs must be quoted: `open "https://...?a=1&b=2"`.
- Scope is enforced by the task egress proxy; an unapproved host fails at navigation.
