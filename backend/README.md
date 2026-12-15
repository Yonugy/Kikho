# Kikho Backend

The project was called KeyCount until November 2026. The Render service and its address (`keycount.onrender.com`), the database, its tables and the environment variable names keep the old name on purpose. See "The rename to Kikho" below.

A small Go API: accounts, device registration, and ingest for the data
the desktop agent collects locally. Written against the stdlib `net/http`
(Go 1.22+ method/path routing, no external router) plus `database/sql` +
`lib/pq` for Postgres, `bcrypt` for password hashing,
`golang-jwt/jwt/v5` for login tokens, and `pressly/goose` for database
migrations.

Where to look:

- [Endpoints](#endpoints) lists every route.
- [Accounts and sign-in](#accounts-and-sign-in) explains signing up,
  signing in, passwords, email verification, account changes and every
  way each can fail.
- [Email](#email), [Migrations](#migrations),
  [Environment variables](#environment-variables) and
  [Third-party setup](#third-party-setup) cover running it for real users.
- The dated sections further down are the history of earlier changes.

## Endpoints

| Method | Path                        | Auth               | What it does |
|---|---|---|---|
| GET  | `/v1/healthz`                | none               | Liveness check |
| POST | `/v1/auth/signup`            | none               | Body `{email, username, password, accept_terms}`. `accept_terms` must be `true` (see "Terms of Use and Privacy Policy"). Creates an unverified account, records when and which version of the terms was accepted, emails a verification link, and returns an access token, a refresh token and `email_verified: false`. Limited to 5 per hour per network address. |
| POST | `/v1/auth/login`              | none               | Body `{email, password}`. Returns an access token, a refresh token and `email_verified`. Same 401 for an unknown email and a wrong password. Limited per address and per email. |
| POST | `/v1/auth/forgot-password`    | none               | Body `{email}`. Always answers 200 with the same body whether or not the email has an account. Emails a reset link if it does. Added 2026-11. |
| POST | `/v1/auth/reset-password`     | none (link token in body) | Body `{token, new_password}`. Sets the password, signs the user out everywhere and marks the email verified. The link works once. Added 2026-11. |
| POST | `/v1/auth/verify-email`       | none (link token in body) | Body `{token}`. Marks the email verified. Added 2026-11. |
| POST | `/v1/auth/resend-verification` | user JWT          | Emails a new verification link and cancels the old one. Answers `already_verified` if there is nothing to do. Added 2026-11. |
| POST | `/v1/auth/confirm-email-change` | none (link token in body) | Body `{token}`. Switches the account to the new email. Added 2026-11. |
| POST | `/v1/agent/register-device`  | user JWT           | Body `{name, platform, app_version}`. Registers a device, returns a device token. `app_version` is optional (sent by Kikho 0.3.0 and later). |
| POST | `/v1/ingest/batch`            | device token       | Accepts an array of `agent.py`'s per-minute buckets |
| GET  | `/v1/me/stats?range=`         | user JWT           | `today` / `week` / `month` / `all` totals + streak + per-day averages (see 2026-09-07 note) |
| GET  | `/v1/me/history?days=`        | user JWT           | Daily rollup rows for the dashboard's History chart + heatmap. `days` defaults to 30, max 366. Only returns days with activity — the frontend zero-fills gaps. |
| GET  | `/v1/me/apps-breakdown?range=`| user JWT           | Per-app keystroke/click totals for `today` / `week` / `month` / `all`, ordered by keystrokes descending. Its `range=today` window is UTC-midnight-relative, not the caller's local day -- fine for week/month/all, but see `day-apps` below for browsing one specific local day accurately. |
| GET  | `/v1/me/day-buckets?since=&until=` | user JWT     | Per-minute activity totals (all apps summed) for an exact `since`/`until` unix-second window -- the caller computes that window as one local calendar day (see `day_buckets.go`'s handler comment for the full contract). Powers the dashboard's intraday timeline. Added 2026-09-01. |
| GET  | `/v1/me/day-apps?since=&until=` | user JWT       | Same since/until contract as `day-buckets`, grouped by `app_name` instead of by minute -- per-app keystroke/click totals for one exact local day. Added 2026-09-02, see the dated section below. |
| POST | `/v1/auth/refresh`            | none (refresh token in body) | Rotates a refresh token: revokes it and returns a fresh (access, refresh) pair. Added 2026-09-02, see the dated section below. |
| GET  | `/v1/me/settings`             | user JWT           | Returns `{username, public_profile, profile_visibility, member_since, email, email_verified, pending_email}`. `profile_visibility` is `everyone`, `friends` or `only_me` (2026-12, see "Profile visibility"). `public_profile` is kept for older clients and is true only for `everyone`. `member_since` was added so the frontend's authenticated Profile tab always has it -- see the dated section below. The last three were added 2026-11. |
| PATCH | `/v1/me/settings`            | user JWT           | Body `{profile_visibility: "everyone" \| "friends" \| "only_me"}`. The old `{public_profile: bool}` still works (true means `everyone`, false means `only_me`). Sending both, neither or an unknown value is 400 `validation`. `everyone` and `friends` need a verified email (403 `email_not_verified` otherwise). |
| POST | `/v1/me/change-password`      | user JWT           | Body `{current_password, new_password}`. Signs every session out and returns a fresh token pair for the caller. 403 `wrong_password` if the current password is wrong. Added 2026-11. |
| POST | `/v1/me/change-email`         | user JWT           | Body `{password, new_email}`. Emails a confirmation link to the new address. The email changes only when that link is opened. Added 2026-11. |
| POST | `/v1/me/delete-account`       | user JWT           | Body `{password}`. Deletes the account and all of its data. Added 2026-11. |
| GET  | `/v1/me/devices`              | user JWT           | Lists the computers currently allowed to upload: `[{id, name, platform, last_seen_at, app_version}]`. `app_version` is null for apps that never report one. Added 2026-11. |
| DELETE | `/v1/me/devices/{id}`       | user JWT           | Switches that device's token off. Its uploaded history stays. Added 2026-11. |
| GET  | `/v1/leaderboards/keystrokes?window=&scope=` | user JWT | Top 50 by total keystrokes. `window` is `daily` / `weekly` / `alltime`, defaults to `daily`. `scope` is `global` (default) or `friends` (you + your accepted friends only), added 2026-09-11. Users with zero activity in the window are omitted. Since 2026-11 the global scope also omits users with an unverified email. |
| GET  | `/v1/leaderboards/streak?scope=` | user JWT       | Top 50 by all-time longest streak (not current streak). `scope` is `global` (default) or `friends`, added 2026-09-11. Same unverified rule as above. |
| GET  | `/v1/users/{username}/public-profile` | optional user JWT | Sign-in optional (2026-12). The owner, anyone for `everyone`, and accepted friends for `friends` get the full profile with `visibility` and `restricted: false`. Everyone else gets 200 `{username, member_since, visibility, restricted: true}`. An unverified owner shows as `only_me` to others. A bad, expired or ended token counts as signed out and never gives 401. Only an unknown username is 404. |
| GET  | `/v1/friends`                 | user JWT           | Returns `{friends, incoming_requests, outgoing_requests}` -- see the 2026-09-11 dated section below. |
| POST | `/v1/friends/request`         | user JWT, verified email | Body `{username}` -- sends a friend request. 409s on self, duplicate, already-friends, or a reverse pending request. 403 `email_not_verified` for an unverified sender since 2026-11. |
| POST | `/v1/friends/{username}/accept` | user JWT, verified email | Accepts an incoming request. 403 `email_not_verified` for an unverified user since 2026-11. |
| POST | `/v1/friends/{username}/decline` | user JWT        | Declines an incoming request, or cancels one you sent -- works from either side. |
| DELETE | `/v1/friends/{username}`    | user JWT           | Removes an existing friendship. |

Two separate token types on purpose: your browser/CLI logs in as a *user*
(JWT), but each installed agent authenticates ingest calls with its own
*device token* from `register-device` — so revoking one machine doesn't
touch your login, and the ingest endpoint never needs your password.

Errors are JSON: `{"error": "a sentence for people"}`. The account
endpoints added in 2026-11 also send `"code"`, one of `validation`,
`invalid_credentials`, `wrong_password`, `email_not_verified`,
`invalid_or_expired_token`, `conflict`, `session_ended` or `rate_limited`.
A 429 adds `"retry_after_seconds"` and a `Retry-After` header.

## Accounts and sign-in

Added 2026-11. This section describes every way an account is created, used, changed and removed. It also lists what can go wrong and what the person sees when it does.

### What an account is

An account has three things a person chooses.

| Item | Rule | Checked when |
|---|---|---|
| Email | Exactly one `@`, no spaces, at most 254 characters. Stored in lowercase. | Signing up, changing email |
| Username | 3 to 30 characters. Letters, numbers, dot, underscore and hyphen only. | Signing up |
| Password | 8 to 72 characters. | Signing up, resetting, changing password |

Three notes on these rules.

- Letter case in an email does not matter. `Me@Example.com` and `me@example.com` are the same account.
- The password is never stored. The database holds a bcrypt hash of it. bcrypt only reads the first 72 bytes of a password, which is why longer ones are refused instead of being cut short without warning.
- The rules apply to new values only. An account created before these rules existed keeps working even if its username would not pass today.

This README never contains real passwords, keys or tokens. Real values live only in `backend/.env` on your own machine and in the Render dashboard. Neither is committed to git.

### The four kinds of secret

| Secret | Who holds it | Lifetime | What it can do |
|---|---|---|---|
| Password | The person | Until they change it | Sign in and approve account changes |
| Access token (a JSON Web Token, JWT) | The browser | 15 minutes | Call the signed-in parts of the Application Programming Interface (API) |
| Refresh token | The browser | 30 days, replaced on every use | Get a new access token without typing the password again |
| Device token | The desktop app on one computer | Until the device is removed | Upload counts for that computer. Nothing else. |

A fifth kind exists only inside emails. It is the single-use token in a verification, reset or email change link. See "Emailed links" below.

### How signing in works

**On the website**

1. The person enters their email and password on `/login`.
2. The server checks the per-address and per-email attempt limits.
3. The server looks up the email and compares the password with the stored hash.
4. If they match the server returns an access token and a refresh token.
5. The browser stores both and opens the dashboard.
6. When the access token expires the next request gets a 401. The website then swaps the refresh token for a new pair and repeats the request. The person does not notice.
7. After 30 days without use the refresh token expires and the person signs in again.

**In the desktop app**

1. The person enters their email and password in the app window.
2. The app signs in exactly like the website does.
3. The app then registers the computer and receives a device token.
4. The app stores the device token and forgets the password. From then on it uploads counts with the device token only.

This is why a password change does not interrupt tracking. The app is not using the password or a browser session.

**Signing in with an unverified email is allowed.** The response carries `email_verified: false` and the features in "Unverified accounts" below stay locked. Sign-in itself is never refused for this reason.

### Scenarios: signing up

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Fills the form correctly | Account is created as unverified. They are signed in. A verification link is emailed. | The dashboard with a "Verify your email" banner | 201 |
| Types an email with no `@` or with spaces | Nothing is created | "Enter a valid email address." | 400 `validation` |
| Picks a username that is too short, too long or has other characters | Nothing is created | "Username must be 3 to 30 characters: letters, numbers, dot, underscore or hyphen." | 400 `validation` |
| Picks a password shorter than 8 or longer than 72 characters | Nothing is created | "Password must be 8 to 72 characters." | 400 `validation` |
| Leaves the terms box unticked, or signs up from KeyCount 0.2.x or the Python agent, which do not send `accept_terms` | Nothing is created and no signup attempt is used up | "To create an account, accept the Terms of Use and Privacy Policy. Sign up on the website at APP_URL/login, or update the desktop app. Signing in to an existing account works as before." The website never sends this request, because its button stays disabled until the box is ticked. | 400 `terms_not_accepted` |
| Uses an email or username that is taken | Nothing is created | "That email or username is already in use." | 409 `conflict` |
| Signs up a sixth time from one network within an hour | Nothing is created | "Too many attempts. Try again in N minutes." | 429 `rate_limited` |
| Signs up while the email provider is down | The account is still created and signed in. The failure is written to the server log. | The dashboard and banner as normal. "Resend link" sends another. | 201 |

### Scenarios: signing in

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Enters the right email and password | Tokens are issued | The dashboard | 200 |
| Enters a wrong password | The failure is counted against that email | "Wrong email or password." | 401 `invalid_credentials` |
| Enters an email with no account | The failure is counted against that email | "Wrong email or password." The answer and the time it takes match a wrong password. | 401 `invalid_credentials` |
| Fails five times for one email within 15 minutes | Further tries for that email are refused until the 15 minutes end. The right password is refused too. | "Too many attempts. Try again in N minutes." | 429 `rate_limited` |
| Makes more than 20 tries from one network within 15 minutes | Further tries from that network are refused | Same message | 429 `rate_limited` |
| Leaves a field empty | Nothing is checked | "Enter your email and password." | 400 `validation` |
| Signs in while the server is asleep | Render's free plan stops an idle server. The first request can take up to about a minute. | The website waits, then shows "Could not reach the server. It may be waking up, so wait a moment and try again." | No response |

A correct sign-in clears the failure count for that email. So does a completed password reset.

### Scenarios: staying signed in

| What happens | Result | What they see | Status and code |
|---|---|---|---|
| Access token expires after 15 minutes | The website refreshes it silently | Nothing | 401 then 200 |
| Refresh token expires after 30 days | Refresh is refused and the browser is signed out | "Your session expired -- please sign in again." | 401 |
| An old refresh token is used a second time | Refused. This is the sign of a copied token. | Signed out as above | 401 |
| Password was reset or changed elsewhere | Every access and refresh token issued before that moment is refused | Signed out as above | 401 `session_ended` |
| Account was deleted | Every token is refused | Signed out as above | 401 `session_ended` |

When the browser is signed out this way the open page stops loading data. The sign-in page appears on the next page change.

### Scenarios: forgot and reset password

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Asks for a reset link for an email that has an account | A link is emailed. It works once and lasts 1 hour. | "If that email has a Kikho account, a reset link is on its way." | 200 |
| Asks for a reset link for an email with no account | Nothing is sent | The identical message | 200 |
| Asks more than 3 times for one email within an hour | Refused, in the same way whether or not the email has an account | "Too many attempts. Try again in N minutes." | 429 `rate_limited` |
| Asks a second time before using the first link | A new link is sent and the first one stops working | Same as the first row | 200 |
| Opens the link and sets a valid new password | The password changes. Every browser is signed out. Other reset links and any pending change of email are cancelled. The email becomes verified. A notice is emailed. | "Password changed" and a Sign in button | 200 |
| Types two different passwords on the reset page | Nothing is sent to the server | "The two passwords do not match." | none |
| Chooses a password outside 8 to 72 characters | The link is not used up | "Password must be 8 to 72 characters." | 400 `validation` |
| Opens a link that is expired, already used or replaced by a newer one | Nothing changes | "This link is invalid or has expired. Please request a new one." and a button to request one | 400 `invalid_or_expired_token` |
| Opens `/reset-password` without a link | Nothing is sent | An explanation and a button to request a link | none |

Desktop apps keep working after a reset. Device tokens are deliberately left alone. They can only upload counts, and cancelling them would silently stop tracking on every computer. A person who wants a computer gone removes it under Settings, Devices.

### Scenarios: verifying an email

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Opens the link from the verification email | The email is marked verified | "Email verified" | 200 |
| Opens the same link again | Nothing changes | "This link is invalid or has expired." with a note that nothing more is needed if the email is already verified | 400 `invalid_or_expired_token` |
| Opens the link after 24 hours | Nothing changes | Same message, with directions to press Resend | 400 `invalid_or_expired_token` |
| Presses "Resend link" | A new link is sent and older ones stop working | "Sent. Check your inbox and your spam folder. Only the newest link works." | 200 |
| Presses "Resend link" more than 3 times in an hour | Refused | "Too many attempts. Try again in N minutes." | 429 `rate_limited` |
| Presses "Resend link" when already verified | Nothing is sent | "Your email is already verified." | 200 |

The link can be opened on any device. It does not need to be the one that signed up.

### Unverified accounts

An unverified account can do everything that only affects the person themselves.

| Can do | Cannot do until verified |
|---|---|
| Sign in on the website and in the desktop app | Appear on the global leaderboard |
| Track, sync and view their own dashboard | Send a friend request |
| Register and remove devices | Accept a friend request |
| Change password or email, delete the account | Let anyone else see their profile stats (`everyone` or `friends`) |

The locked actions answer 403 with code `email_not_verified` and the sentence "Verify your email to use this." The global leaderboard does not return an error. It leaves the person out, and the website shows a note explaining why. The profile page of an unverified account shows as private (`only_me`) to everyone but the owner.

Every account that existed before this release counts as verified.

### Scenarios: changing the password

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Enters the right current password and a valid new one | The password changes. Every other browser is signed out. This browser gets fresh tokens and stays signed in. Unused reset links and any pending change of email are cancelled. A notice is emailed. | "Password changed. Every other browser was signed out." | 200 |
| Enters a wrong current password | Nothing changes. They stay signed in. | "That password is not correct." | 403 `wrong_password` |
| Enters a wrong current password five times within 15 minutes | Further tries are refused for the rest of the 15 minutes | "Too many attempts. Try again in N minutes." | 429 `rate_limited` |
| Chooses a new password outside 8 to 72 characters | Nothing changes | "Password must be 8 to 72 characters." | 400 `validation` |
| Types two different new passwords | Nothing is sent | "The two new passwords do not match." | none |

### Scenarios: changing the email

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Enters a new email and the right password | A confirmation link goes to the new address. A notice goes to the current address. The email does not change yet. | "We sent a confirmation link to ..." and a "waiting" note in Settings | 200 |
| Opens the link sent to the new address within 1 hour | The email changes and counts as verified. A notice goes to the old address. | "Email changed" | 200 |
| Does not open the link | Nothing changes. The link expires after 1 hour. | The old email stays | none |
| Resets or changes the password before opening the link | The link is cancelled and nothing changes | The old email stays. Opening the link shows the invalid link message. | none |
| Opens the link | Besides switching the email, every other unused link (reset, verification) is cancelled, because they were sent to the old address | | |
| Enters a wrong password | Nothing is sent | "That password is not correct." | 403 `wrong_password` |
| Enters an address that is not a valid email | Nothing is sent | "Enter a valid email address." | 400 `validation` |
| Enters their current email as the new one | Nothing is sent | "That is already your email." | 400 `validation` |
| Enters an address another account uses | Nothing is sent | "That email is already in use." | 409 `conflict` |
| Opens the link after someone else registered that address | Nothing changes | "That email is now used by another account. Your email was not changed." | 409 `conflict` |
| Opens an expired or used link | Nothing changes | "This link is invalid or has expired. Please request a new one." | 400 `invalid_or_expired_token` |

### Scenarios: deleting the account

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Enters the right password and types their username to confirm | The account and everything listed below are deleted. A notice is emailed. | They are signed out and returned to the home page | 200 |
| Enters a wrong password | Nothing is deleted | "That password is not correct." | 403 `wrong_password` |
| Types the username wrongly | The delete button stays disabled | Nothing is sent | none |

Deleting an account removes all of this from the server.

| Table | What is removed |
|---|---|
| `users` | The account itself with its email, username and password hash |
| `devices` | Every registered computer. Their device tokens stop working. |
| `activity_buckets` | Every per-minute count |
| `daily_rollups` | Every per-day total |
| `streaks` | The current and longest streak |
| `refresh_tokens` | Every signed-in session |
| `friendships` | Every friend and every pending request in both directions |
| `email_tokens` | Every unused emailed link |

Nothing is kept and it cannot be undone. The email and username become free for a new account.

One thing is not deleted. The desktop app keeps its own data file on each computer and the server cannot reach it. Uninstalling the app or deleting that file removes it.

### Scenarios: devices

| What the person does | What happens | What they see | Status and code |
|---|---|---|---|
| Opens Settings, Devices | Active devices are listed with their system and last sync time | The list | 200 |
| Presses Remove and then "Yes, remove" | That device's token is switched off. What it already uploaded stays. | "Removed NAME. It can no longer upload to your account." | 200 |
| The removed computer tries to sync | The upload is refused. The app keeps counting locally. | In Kikho 0.3.0 and later, "This device was removed from your account. Sign in again." The older KeyCount app shows "sync failed (401)". | 401 |
| Signs in again on that computer | It is registered as a new device and uploads what it had queued | It appears in the list again | 201 |

### Emailed links

Verification, reset and email change links all work the same way.

- The link carries a random token of 64 characters.
- The database stores only a SHA-256 hash of that token. A copy of the database cannot be turned back into working links.
- Each link works once. Accepting it and marking it used happen in one database statement, so two requests arriving together cannot both succeed.
- Each link expires. Verification lasts 24 hours. Reset and email change last 1 hour.
- Asking for a new link of the same kind cancels the older unused ones.
- Resetting or changing the password cancels every unused reset link and any pending change of email. A change started by someone who knew the old password cannot be finished afterwards.
- Confirming a new email cancels every other unused link, because they were all sent to the old address.
- The token sits after the `#` in the address, for example `/reset-password#token=...`. Browsers never send that part to a server, so the token does not end up in a server log.
- A wrong, expired, used and cancelled link all get the same answer. The server does not say which it was.

### Attempt limits

| Action | Per network address | Per email or account |
|---|---|---|
| Sign in | 20 tries in 15 minutes | 5 failures in 15 minutes for one email. A success clears them. |
| Sign up | 5 in 1 hour | none |
| Forgot password | 10 in 1 hour | 3 in 1 hour for one email |
| Resend verification | 10 in 1 hour | 3 in 1 hour for one account |
| Reset password, verify email, confirm email change | 20 in 15 minutes | none |
| Wrong current password when changing password or email, or deleting | none | 5 in 15 minutes for one account |

A refused request gets status 429. The response has a `Retry-After` header in seconds, the same number as `retry_after_seconds` in the body, and a sentence such as "Too many attempts. Try again in 12 minutes."

The limits are kept in memory. They reset when the server restarts, which on Render's free plan includes waking from sleep. Uploads from the desktop app have their own older limit of about 20 per minute for each device. See `ratelimit.go`.

**Finding the real network address.** On Render the server never sees the visitor's connection. The address arrives in the `X-Forwarded-For` header as a chain. Each proxy adds the address it received the request from, and nothing removes what the visitor sent to begin with. The left end of the chain can therefore be faked. `TRUSTED_PROXY_HOPS` is how many trusted proxies add an entry, counted from the right end. `0` ignores the header and uses the connection itself, which is right for local development. `1` uses the last entry. On Render the value is `3`. Checked on the live site on 2026-11-19, the header looks like `visitor, cloudflare-edge, render-internal`, for example `27.x.x.x, 172.70.x.x, 10.27.x.x`: Cloudflare adds the visitor, Render's network adds Cloudflare, and Render's local proxy adds its internal address. A faked header only adds entries in front of the visitor, so counting 3 from the right still finds the real address. If Render changes its setup, check again with `LOG_CLIENT_IP=1`: sign in and compare the logged "chosen" address with your own public address. A number that is too high falls back to the connection's own address, shared by every visitor. A number that is too low picks a Cloudflare or Render address, shared by many visitors. Neither lets a faked header pick the address. If the chain is shorter than expected the connection's own address is used. IPv6 addresses are grouped by their first 64 bits.

### What stops mistakes and abuse

| Risk | What prevents it |
|---|---|
| A copy of the database being used to sign in | Passwords are bcrypt hashes. Refresh tokens and emailed link tokens are stored as SHA-256 hashes. |
| Guessing a password | The per-email and per-network sign-in limits |
| Finding out which emails have accounts | Sign in gives the same answer in the same time for an unknown email and a wrong password. Forgot password gives the same answer, limit and timing either way. A private or missing profile both answer 404. |
| A reset link being used twice or late | Single use, 1 hour lifetime, cancelled by a newer link, by a password change and by an email change |
| Someone who knew the old password finishing an email change after the owner resets it | A password reset or change cancels pending email changes |
| A reset leaving a thief signed in | A reset or password change revokes every refresh token and refuses every access token issued before it |
| A changed email locking the owner out by mistake | The email only changes after the new address opens its link. The old address is told at both steps. |
| A faked `X-Forwarded-For` header dodging the limits | Only entries added by trusted proxies are read. See above. |
| The same person registering twice with different letter case | Emails are stored and compared in lowercase. The database refuses any other form. |
| A long password being silently shortened | Passwords over 72 characters are refused with a clear message |
| A wrong current password signing the person out | Those answers use 403. The website treats only 401 as a lost session. |
| A slow or failed email provider breaking a request | Email is sent in the background. A failure is logged with the recipient and subject, never the link. |
| A deploy with email half configured | With `EMAIL_PROVIDER=brevo` the server refuses to start unless the key and sender are set |
| A migration running against a database it does not match | The baseline check. See "Migrations". |
| A deleted account's data lingering | One delete removes every related row through the database's own rules, proven by a test |

### Known limits

These are stated plainly so nothing here is a surprise later.

- Attempt limits live in memory and reset when the server restarts.
- An access token issued in the very same second as a password reset or change keeps working until it expires, at most 15 minutes later. Tokens carry a time in whole seconds.
- Changing the email does not sign other browsers out.
- Emails that fail to send are only visible in the server log. Nobody is alerted.
- The notice emails do not include a support address because none is configured in the backend.
- Device tokens are stored in the database as they are, not as hashes. This is unchanged from before.
- Two usernames that differ only in letter case are still two different usernames.
- The website does not sign out on the server when "Sign out" is pressed. It forgets its tokens and they expire by themselves.

## Email

Every email goes through one small interface in `email.go`. The provider is chosen by environment variables, so switching needs no code change.

| `EMAIL_PROVIDER` | What it does | Needs |
|---|---|---|
| `console` or unset | Prints each email, including its link, to the server log. Nothing is sent. Use this for development. | nothing |
| `brevo` | Sends through Brevo's web API | `BREVO_API_KEY` and `EMAIL_FROM` |

The emails sent are verification, password reset, confirm new email, password changed, email change requested, email changed and account deleted.

**Without your own domain.** Brevo's free plan sends about 300 emails a day and lets you use a single address you have confirmed as the sender. Because that address is not on a domain you control, Brevo rewrites the visible sender to one of its own addresses, and some mail may land in spam. Sending to real people was not tested from the development workspace.

**Once you own a domain.**

1. In Brevo, add the domain and copy the records it shows.
2. At your domain registrar, add those records. They are a Brevo code, a DomainKeys Identified Mail (DKIM) record and a Domain-based Message Authentication, Reporting and Conformance (DMARC) record.
3. In Brevo, add a sender on the domain such as `noreply@yourdomain`.
4. On Render, change `EMAIL_FROM` to that address.

No code changes. If the website also moves to the domain, change `APP_URL` and `ALLOWED_ORIGINS` on Render too.

## Migrations

Added 2026-11. The schema used to be one block of `CREATE TABLE IF NOT EXISTS` that ran on every start. That can create a table but can never change one. The schema is now a numbered list of files in `migrations/`, applied once each and in order by [goose](https://github.com/pressly/goose). Which ones have run is recorded in the `goose_db_version` table.

| File | What it does |
|---|---|
| `00001_baseline.sql` | The schema exactly as the old code created it |
| `00002_accounts.sql` | Lowercase emails, email verification, session ending, device removal, the `email_tokens` table |
| `00003_terms.sql` | `terms_accepted_at` and `terms_version` on `users`, both empty for existing accounts |
| `00004_device_version.sql` | `app_version` on `devices`, empty until a device reports one |
| `00005_profile_visibility.sql` | `profile_visibility` on `users`. Public profiles become `everyone`, private ones `only_me`, new accounts start as `friends` |

**When they run.** On every server start, before it accepts requests. If a migration fails the server does not start. Each migration runs inside one transaction, so a failure leaves nothing half done.

**An existing database.** A database made by the old code has the tables but no history. On the first start the server compares the live tables with the baseline file. It checks every column with its type, whether it can be empty and its default. It also checks every index and every constraint. If they match, migration 1 is recorded as applied without being run and later migrations then run normally. If anything differs the server changes nothing, prints each difference and stops. The comparison builds the baseline in a scratch schema inside a transaction that is always rolled back.

**Commands.**

```bash
go run . migrate status     # list migrations and whether each has run
go run . migrate up         # apply anything pending, then exit
go run . migrate baseline   # only check an existing database and record the baseline
```

Each uses `DATABASE_URL`, so it can be pointed at any database from your own machine.

**Adding a migration.**

1. Create `migrations/00006_short_name.sql`. Use the next number, and add it to `allVersions` in `migrate_test.go`.
2. Put the change under `-- +goose Up` and its reverse under `-- +goose Down`.
3. Never edit a migration that has already run anywhere. Write a new one instead.
4. Run the tests. They apply every migration to an empty database and to an old-style one.

**Backing up first.** Do this before the first deploy of this release and before any migration that changes existing data.

1. In the Neon dashboard, create a branch from your main branch. A branch is an instant copy you can return to.
2. For a second copy on your own machine, run `pg_dump "YOUR_NEON_CONNECTION_STRING" -Fc -f keycount-backup.dump`. Keep the file outside the repository.

**Trying it on a copy first.** If the live database differs from the baseline, or two accounts share an email apart from letter case, the server refuses to start, so the site is down until it is fixed. To find out before deploying, run `migrate up` against a Neon branch made from main, as described under "Third-party setup".

**Going back.** There is no command to undo a migration. The `Down` sections document the reverse of each change and are not wired to a command. To go back, restore the Neon branch or the dump made before the deploy, then redeploy the previous version.

## Environment variables

| Variable | Required | Default | Meaning |
|---|---|---|---|
| `DATABASE_URL` | yes in production | local `keycount` database | Postgres connection string. On Neon use the **direct** string (Connect, Connection pooling off), never the `-pooler` one. See "Database connection" below. |
| `JWT_SECRET` | yes | none | Long random string that signs access tokens |
| `ADDR` | no | `:8080` | Address the server listens on |
| `ALLOWED_ORIGINS` | yes in production | `http://localhost:5173` | Website addresses allowed to call the API from a browser, separated by commas |
| `APP_URL` | yes in production | `http://localhost:5173` | Public address of the website. Emailed links point here. |
| `EMAIL_PROVIDER` | no | `console` | `console` or `brevo` |
| `BREVO_API_KEY` | with `brevo` | none | Brevo API key. Secret. |
| `EMAIL_FROM` | with `brevo` | none | Sender address confirmed in Brevo |
| `EMAIL_FROM_NAME` | no | `Kikho` | Sender display name |
| `TRUSTED_PROXY_HOPS` | no | `0` | See "Attempt limits". `3` on Render. |
| `LOG_CLIENT_IP` | no | off | Set to `1` to log how the network address was chosen. Any other value, such as `0`, is off. For a one-time check only. |
| `TEST_DATABASE_URL` | tests only | none | A database whose name ends in `_test`. The tests erase it. |

## Database connection

Use Neon's direct connection string for `DATABASE_URL`, not the pooled one (the host name of a pooled string contains `-pooler`).

Why: the Postgres driver here (`lib/pq`) sends a query with parameters in two steps. Neon's pooler (PgBouncer in transaction mode) can hand the second step to a different database connection, which then runs another request's query. Found on the live site on 2026-12-06: the dashboard's By app list sometimes showed per-minute timestamps such as `2026-12-04 16:53:00+00` instead of app names (the hourly chart's rows, read as if they were app rows), and the dashboard often showed red "Couldn't load" lines on first open. Refreshing fixed it each time. Writes take the same path, so a swapped write could change the wrong row. Switching Render's `DATABASE_URL` to the direct string fixed it.

One backend instance with Go's connection pool stays far below Neon's limit for direct connections. If the backend is ever run as several instances, or the pooled string is needed again, switch the driver to one that works with transaction pooling first.

## Third-party setup

Steps on other websites for this release. Menu names may differ slightly from what is written here.

**Brevo, any time before the deploy**

1. Create a free account.
2. Add a sender with your own email address and confirm it from the email Brevo sends.
3. Create an API key. Brevo may first ask you to complete your profile or activate transactional email.
4. Keep the key private. It goes only into Render and your local `backend/.env`.

**Before the deploy**

1. Neon. Create a backup branch as described under "Migrations" and leave it untouched.
2. Neon. Create a second branch from main for a dry run, for example `migration-test`, and copy its connection string.
3. Your machine, in `backend/`. Run `DATABASE_URL="MIGRATION_TEST_CONNECTION_STRING" go run . migrate up`. This runs the real migrations against the copy. It should print that the database matches the baseline and that migration 2 was applied. If it prints differences or an error instead, stop and do not deploy: the live server would refuse to start in the same way. Then delete the `migration-test` branch.
4. Render, in the Environment tab of the backend service. Add `APP_URL`, `EMAIL_PROVIDER=brevo`, `BREVO_API_KEY`, `EMAIL_FROM`, `EMAIL_FROM_NAME`, `TRUSTED_PROXY_HOPS=3` and, for the first check only, `LOG_CLIENT_IP=1`. Confirm `ALLOWED_ORIGINS` still lists the website address.

**The deploy**

1. Commit and push. Render and Vercel redeploy from the push.
2. In the Render logs, find the line that says the existing database matches the baseline and the line that says migration 2 was applied.
3. Sign in once. Find the `client-ip check` line and confirm the chosen address is your own public address. Then remove `LOG_CLIENT_IP`.
4. Vercel needs no new settings. Confirm its deploy finished.
5. On the live site, sign up with a test email, verify it, reset the password, change the email, remove a device and delete the test account. Check the spam folder.

## Profile visibility

Added 2026-12 (migration 00005). Who can see the stats on `/u/username`, chosen in the website's Settings:

| Setting | Who sees the stats |
|---|---|
| `everyone` | anyone with the link, signed in or not |
| `friends` | accepted friends. The default for new accounts |
| `only_me` | nobody but the owner |

- **Everyone else** gets the username and join date only, with `restricted: true`, like a private Instagram page. So the page now tells apart a username that exists from one that does not (404). That is the agreed trade for showing private profiles this way.
- **The owner** always sees the full page.
- **An unverified email** shows as `only_me` to others whatever the setting, and PATCH refuses `everyone` and `friends` until the email is verified.
- **Sign-in is optional** on that endpoint (`viewerID` in `auth.go`). A bad, expired or ended token counts as signed out and never gives 401, because the website signs you out on any 401. The website refreshes an expired access token before asking (`fetchPublicProfile` in `web/src/api.ts`), so a friend is not shown the private view after 15 minutes.
- **Existing accounts** kept what they had: public became `everyone`, private became `only_me`.
- **`public_profile`** stays and is updated together with `profile_visibility` (true only for `everyone`), so older clients and a rollback still work.
- **Friend requests** do not depend on the setting. Anyone signed in and verified can still send one.

## Terms of Use and Privacy Policy

Added 2026-11. The website has a Privacy Policy at `/privacy` and Terms of Use at `/terms` (text in `web/src/content/legal/`).

- **Signup** must send `"accept_terms": true`. The server stores the time in `terms_accepted_at` and the constant `TermsVersion` from `terms.go` in `terms_version`. Without it the answer is 400 `terms_not_accepted` and nothing is created.
- **Who sends it.** The website, once its checkbox is ticked. Kikho 0.3.0 and later, whose sign-up form says that creating an account means agreeing. KeyCount 0.2.x and the Python agent do not send it, so creating an account from them is refused with a sentence that points to the website. Signing in from any version works as before.
- **Existing accounts** keep both columns empty and are never blocked.
- **A new version of the terms.** Change `TermsVersion` and `LEGAL_LAST_UPDATED` in `web/src/content/legal/meta.ts` together. New signups then record the new version. Existing users are not asked again: nothing in the code does that yet. The current version is `2026-12-06`, when the Privacy Policy started describing profile visibility.

## The rename to Kikho

The product was renamed from KeyCount to Kikho in November 2026, with the website moving to `https://kikho.app`. The backend changed only its wording: email subjects and text, the default sender name and log lines.

**Kept on purpose**

- The address `https://keycount.onrender.com`. Every installed desktop app, KeyCount 0.2.x and Kikho 0.3.0 alike, sends its counts there.
- The database, its tables and every environment variable name.
- Sign-in tokens. Nobody is signed out by the rename. Browsers keep sign-ins per website address, so on `kikho.app` each person signs in once, while the old address keeps them signed in.
- The Go module and binary name `keycount-backend`, so Render's build and start commands keep working.

**Values on Render after the rename**

| Variable | Value |
|---|---|
| `APP_URL` | `https://kikho.app` |
| `ALLOWED_ORIGINS` | `https://kikho.app,https://www.kikho.app,https://key-count.vercel.app` |
| `EMAIL_FROM` | `noreply@kikho.app`, confirmed as a sender in Brevo |
| `EMAIL_FROM_NAME` | `Kikho` |
| `TRUSTED_PROXY_HOPS` | `3`, unchanged |
| `LOG_CLIENT_IP` | `0` or unset |

`https://key-count.vercel.app` stays in `ALLOWED_ORIGINS` while the old website address still serves the site. KeyCount 0.2.x apps only let that address read per-key stats, so it is kept until most people run Kikho. `https://www.kikho.app` is only needed if `www` serves the site instead of redirecting to `kikho.app`. It does no harm either way.

### Moving the backend to its own domain

Not done yet. If the backend later gets an address such as `api.kikho.app`, do it in this order:

1. Render, backend service, **Settings**, **Custom Domains**: add `api.kikho.app`.
2. Where the DNS for `kikho.app` is managed, add the record Render shows, normally a CNAME named `api` pointing at `keycount.onrender.com`.
3. Wait until Render shows the domain as verified with a certificate. Open `https://api.kikho.app/v1/healthz` to check it answers.
4. Set `LOG_CLIENT_IP=1`, sign in through the new address and check the `client-ip check` line, because the proxy chain can differ on a custom domain. Adjust `TRUSTED_PROXY_HOPS` if needed, then set `LOG_CLIENT_IP` back to `0`.
5. Vercel: set `VITE_API_URL=https://api.kikho.app` and redeploy the website.
6. Never turn off the `onrender.com` address in Render. Both addresses reach the same service, so installed apps keep working without any change.
7. Only after the new address has worked for a while, change `DEFAULT_BACKEND_URL` in `tauri/src-tauri/src/sync.rs` and release a new app version. Apps move over as people update, without signing in again.

## Tests

```bash
createdb keycount_test
TEST_DATABASE_URL="postgres://keycount:keycount@localhost:5432/keycount_test?sslmode=disable" go test ./...
```

Tests that need a database are skipped when `TEST_DATABASE_URL` is not set. They erase the database they are given, so they refuse to run unless its name ends in `_test`. They cover link expiry and reuse, the attempt limits, the session ending rules, the unverified account rules, account deletion, profile visibility for every kind of visitor and the migrations including the baseline check.


## CORS

The dashboard (`../web`) runs on a different origin (`localhost:5173` in
dev) than this API (`localhost:8080`), so `main.go` wraps the router in
`corsMiddleware`. Until 2026-09-02 this was a flat `Access-Control-Allow-Origin: *`
-- fine while the only browser ever talking to this API was one
developer's own localhost frontend, but no longer true once leaderboards
and public profiles meant other people's browsers would hit it too. It's
now a configurable allowlist: set `ALLOWED_ORIGINS` (comma-separated) in
`.env`, defaulting to `http://localhost:5173` if unset so local dev keeps
working with zero config. The middleware echoes back the request's
`Origin` header only when it's in the allowlist (plus `Vary: Origin`, so a
cache doesn't serve one origin's preflight response to another) --
same pattern `agent.py`'s own local CORS handling already used. `OPTIONS`
preflight still gets a 204.

Fixed 2026-11: the allowed methods list was `GET, POST, PATCH, OPTIONS`.
`DELETE` was missing even though "remove friend" has always used it, so a
browser on another origin (the Vercel site calling the Render API) would
refuse to send that request. `DELETE` is now listed, and `Retry-After` is
exposed so the website can read it on a 429. This was found by reading
the code and was not confirmed against the live site.

## Database schema

Everything below is created by the versioned migrations in `migrations/`,
which run automatically on startup (see [Migrations](#migrations)). Until
2026-11 this was a single `CREATE TABLE IF NOT EXISTS` block in `db.go`.
The schema is based on section 4.4 of the system design doc, trimmed to
what auth + ingest + stats actually need. A `friendships` table was added
2026-09-11 and an `email_tokens` table in 2026-11.

Eight tables, plus `goose_db_version` which records which migrations ran:

### `users`
One row per account.

| column | type | meaning |
|---|---|---|
| `id` | integer, auto-incrementing | primary key, referenced by every other table |
| `email` | text, unique | login identifier, always stored in lowercase since 2026-11 (the database refuses anything else) |
| `username` | text, unique | display name |
| `password_hash` | text | your password, never stored in plain text -- run through `bcrypt` before saving |
| `created_at` | timestamp | when you signed up |
| `public_profile` | boolean | kept in step with `profile_visibility`: true only for `everyone`. Read by the friends list and leaderboards for older clients |
| `profile_visibility` | text | who can see the profile stats: `everyone`, `friends` (default for new accounts) or `only_me`. Added 2026-12 |
| `email_verified_at` | timestamp, nullable | when the email was verified. Empty means not verified. Accounts that existed before 2026-11 were filled in with their sign-up time. |
| `sessions_valid_after` | timestamp | access tokens issued before this moment are refused. Moved forward by a password reset or change. |
| `terms_accepted_at` | timestamp, nullable | when the Terms of Use and Privacy Policy were accepted at signup. Empty for accounts made before 2026-11-26. |
| `terms_version` | text, nullable | which version was accepted, the value of `TermsVersion` in `terms.go` at the time |

### `devices`
One row per machine you've registered with `agent.py --register`.

| column | type | meaning |
|---|---|---|
| `id` | integer, auto-incrementing | primary key |
| `user_id` | integer | which user this device belongs to (points at `users.id`) |
| `name` | text | your hostname, e.g. `Yongs-MacBook-Neo.local` |
| `platform` | text | e.g. `darwin` |
| `device_token` | text, unique | the secret `agent.py` uses to authenticate ingest calls -- separate from your login password on purpose, so a leaked device token can't log in as you |
| `last_seen_at` | timestamp | updated every time this device successfully calls `/v1/ingest/batch` |
| `revoked_at` | timestamp, nullable | set when the user removes the device in Settings. A revoked device's token is refused. Its row and history stay. Added 2026-11. |
| `app_version` | text, nullable | the desktop app version this device last reported, from `app_version` at registration or the `X-App-Version` header on uploads. Values that do not look like a version are ignored, and an upload without the header keeps the old value. Null for KeyCount 0.2.x and the Python agent, which never send it. Added 2026-11 (migration 00004). |

### `activity_buckets`
The raw data -- one row per minute of activity per app, per device. This is
what `agent.py`'s local `events_buffer` rows turn into once synced.

The schema has always allowed several rows for the same minute (the
uniqueness rule below is keyed on `app_name` too, not just
`bucket_start`), but until 2026-09-02 the agent only ever produced one:
`flush_bucket()` sampled the foreground app once, at the moment the
once-a-minute timer fired, and credited the whole minute to it. As of
2026-09-02 (see the dated section further down) it instead samples the
app on every keypress, so a minute where you typed in two apps now
correctly arrives as two rows -- one per app, each with its own share of
that minute's keystrokes. Mouse activity (clicks, distance) still lands on
a single row (whichever app was foreground when the minute's timer fired)
-- that part was a deliberate scope decision, not an oversight.

| column | type | meaning |
|---|---|---|
| `id` | bigint, auto-incrementing | primary key |
| `user_id` | integer | owner |
| `device_id` | integer | which machine this activity came from |
| `bucket_start` | timestamp | the minute this row covers |
| `app_name` | text | foreground app during that minute (e.g. "VS Code") |
| `keystrokes` | integer | count for that minute |
| `backspaces` | integer | count for that minute |
| `clicks` | integer | mouse clicks that minute |
| `mouse_distance` | integer | mouse travel in pixels that minute |

There's also a uniqueness rule on `(user_id, bucket_start, device_id,
app_name)` -- it's what makes re-syncing the same bucket a safe no-op
instead of double-counting.

### `daily_rollups`
Pre-summed totals per user per day, so `/v1/me/stats` doesn't have to
re-sum every `activity_buckets` row on every request (per design doc
section 4.1). One row per `(user, date)`, updated incrementally every time
a new bucket is ingested.

| column | type | meaning |
|---|---|---|
| `user_id` | integer | owner |
| `date` | date | which day this row summarizes |
| `total_keystrokes` | integer | running sum for the day |
| `total_clicks` | integer | running sum for the day |
| `active_minutes` | integer | how many of that day's minutes had any activity |

### `streaks`
One row per user, tracking your current and longest "active day" streak
(a day counts as active if it has at least one minute of activity).

| column | type | meaning |
|---|---|---|
| `user_id` | integer | primary key -- one row per user |
| `current_streak` | integer | consecutive active days, ending today or yesterday |
| `longest_streak` | integer | best streak ever recorded |
| `last_active_date` | date | the most recent day counted -- used to decide whether a new active day extends the streak or resets it |

### `refresh_tokens`
Added 2026-09-02 for the real refresh-token flow (see the dated section
below) -- one row per issued refresh token.

| column | type | meaning |
|---|---|---|
| `id` | bigint, auto-incrementing | primary key |
| `user_id` | integer | owner |
| `token_hash` | text, unique | SHA-256 of the raw refresh token -- never the raw value itself, same reasoning as `password_hash`/`device_token` |
| `created_at` | timestamp | when this token was issued |
| `expires_at` | timestamp | 30 days after issuance |
| `revoked_at` | timestamp, nullable | set the moment this token is used (rotation), and since 2026-11 for every token of a user when their password is reset or changed |

### `email_tokens`
Added 2026-11. One row per emailed link: verify email, reset password or
confirm a change of email. See "Emailed links" above for the rules.

| column | type | meaning |
|---|---|---|
| `id` | bigint, auto-incrementing | primary key |
| `user_id` | integer | whose link this is |
| `purpose` | text | `verify_email`, `reset_password` or `change_email` |
| `token_hash` | text, unique | SHA-256 of the token in the link, never the token itself |
| `new_email` | text, nullable | only for `change_email`: the address being switched to |
| `created_at` | timestamp | when the link was made |
| `expires_at` | timestamp | 24 hours later for verification, 1 hour for the other two |
| `used_at` | timestamp, nullable | set when the link is accepted, or when a newer link of the same kind replaces it |

### `friendships`
Added 2026-09-11. One row per friend pair, not two -- see the dated
section further down for why.

| column | type | meaning |
|---|---|---|
| `requester_id` | integer | who sent the request (points at `users.id`) |
| `addressee_id` | integer | who received it |
| `status` | text | `pending` or `accepted` -- flipped in place on accept, never a second row |
| `created_at` | timestamp | when the request was sent |
| `responded_at` | timestamp, nullable | when it was accepted (still null while pending) |

Primary key is `(requester_id, addressee_id)`, and a functional unique
index on `(LEAST(requester_id, addressee_id), GREATEST(requester_id,
addressee_id))` stops the same pair from having rows in both directions
at once. A `CHECK (requester_id <> addressee_id)` blocks self-friending
at the DB level. Declining or unfriending deletes the row outright --
no tombstone -- so the same pair can request again later.

### How a row actually gets written where

1. `agent.py` syncs a bucket -> `POST /v1/ingest/batch` -> a new row in
   `activity_buckets` (unless that exact bucket already exists, in which
   case nothing happens).
2. Right after that insert, in the same transaction: `daily_rollups` for
   that user+day gets incremented by that bucket's numbers. `active_minutes`
   specifically only increments the first time a given `bucket_start` (for
   this user+device) is seen with any activity across the whole request --
   see the 2026-09-02 note below for why that dedup exists.
3. If the bucket had any activity, `streaks` gets checked/updated for that
   user (extend if yesterday was also active, otherwise reset to 1). This
   check runs for every activity-bearing row, not just the one that
   incremented `active_minutes` -- `updateStreak` is idempotent per
   *calendar day* (it no-ops once `last_active_date` already equals
   today), so calling it more than once for the same day is harmless, and
   decoupling it from the active-minutes dedup keeps the two concerns
   separate.

`/v1/me/stats` only ever reads from `daily_rollups` and `streaks` -- never
`activity_buckets` directly -- which is why it stays fast no matter how
much raw history piles up.

### 2026-09-02: per-app keystroke accuracy, without syncing key identity

Before this date, the "By app" breakdown (`apps-breakdown`, and the
now-added `day-apps`) was hidden on the frontend -- see the note in
`../web/README.md` and in `TodayView.tsx` -- because it was built on a
once-a-minute foreground-app snapshot. A quick alt-tab into another app
for 10 seconds mid-minute got zero credit; the whole minute's keystrokes
went to whichever app happened to be focused the instant the flush timer
fired. That made per-app numbers actively misleading, not just imprecise.

The fix is entirely on the "which app gets credit" side, not the "what
data leaves the device" side -- **no new category of data syncs to the
backend**. `agent.py` already synced per-app keystroke *counts* (just
inaccurately attributed); it still never syncs which physical key was
pressed (`key_counts`, the local per-key table, remains local-only -- see
the PRIVACY NOTE at the top of `agent.py`). Concretely:

- `agent.py`'s `flush_bucket()` now samples the foreground app on every
  keypress (reusing `_sample_app()`, the same throttled sampler that's
  made the local Keys tab's per-app filter accurate since 2026-08-31)
  instead of once per minute, and emits one `events_buffer` row per app
  that had keystrokes during that minute. Mouse clicks/distance still use
  the old once-a-minute sample, folded into whichever app-row matches it
  -- a deliberate scope decision (keystroke accuracy was the priority).
- This requires **no schema change** here -- `activity_buckets`'s
  `UNIQUE (user_id, bucket_start, device_id, app_name)` already supported
  multiple app-rows per minute, it just was never exercised until now.
- `handleIngestBatch` (`ingest.go`) gained a dedup step so a minute that
  now arrives as several app-rows doesn't inflate `active_minutes`: before
  the insert loop, it queries which `bucket_start` values (for this
  user+device) already have an activity-bearing row -- from a prior sync
  *or* an earlier row in this same batch -- and only counts a
  `bucket_start` as newly-active once. `total_keystrokes`/`total_clicks`
  still sum every row normally; only the per-minute "was this minute
  active" bit is deduped.
- New endpoint `GET /v1/me/day-apps?since=&until=` (see the table above)
  is what actually surfaces this: per-app totals for one exact local day,
  used by the Day view's restored "By app" section.

Tested against a real local Postgres + this real Go binary (not mocked):
single-app-per-minute regression case, a minute split across two apps
(active_minutes counted once, not twice), a resynced/duplicate batch
(no double-count), and a third app-row for the same minute arriving in a
*separate* later sync call (exercises the cross-batch, not just in-batch,
side of the dedup).

### 2026-09-02: multi-user + leaderboards -- refresh tokens, CORS lockdown, ingest rate limiting, global leaderboards, opt-in public profiles

This is the phase where other people's browsers and devices started
talking to this API for the first time -- everything up to this point was
built and tested against exactly one user's own localhost dashboard. That
changed several things that were fine as an MVP shortcut but not once
strangers' requests are in the mix:

- **Refresh tokens.** `issueToken` (one flat 7-day JWT) became
  `issueTokenPair`: a 15-minute access token plus a 30-day, rotating
  refresh token (new `refresh_tokens` table, see above). Every
  `POST /v1/auth/refresh` call revokes the token it was given and issues a
  brand new pair -- reusing an already-rotated refresh token is rejected
  with "refresh token already used," the standard signal that a token has
  leaked. A stolen-but-unused access token now has a 15-minute blast
  radius instead of 7 days.
- **CORS lockdown.** See the CORS section above -- `*` became a
  configurable `ALLOWED_ORIGINS` allowlist.
- **Ingest rate limiting** (`ratelimit.go`). A per-device in-memory token
  bucket (stdlib only, no new Go module) guards `/v1/ingest/batch`: 20
  requests, refilling at 1/3s (~20/min sustained) -- generous relative to
  the agent's actual ~once-a-minute sync cadence, meant to stop a flood
  (compromised device token, buggy retry loop) rather than police normal
  usage. Keyed per-device, so one compromised/misbehaving device doesn't
  affect your other devices.
- **Leaderboards** (`leaderboards.go`) -- `GET
  /v1/leaderboards/keystrokes?window=daily|weekly|alltime` and `GET
  /v1/leaderboards/streak`, top 50, descending. Global by default; both
  endpoints also take `scope=friends` as of 2026-09-11 (you + your
  accepted friends only) -- see that dated section below.
  Users with zero activity in the window are excluded rather than shown
  at the bottom with a zero. Ranked by `longest_streak` (best ever), not
  current streak, on the streak board -- rewards all-time consistency
  over whoever happens to be mid-streak right now.
- **Opt-in public profile pages.** The `users.public_profile` column
  existed in the schema since Phase 2 but was unused until now. New
  `GET`/`PATCH /v1/me/settings` toggles it; new
  `GET /v1/users/{username}/public-profile` serves the page's data with
  **no auth required** (the entire point of a shareable link) and 404s
  identically for a nonexistent username and an existing-but-private one,
  so the endpoint can't be used to enumerate valid usernames by response
  shape. Each leaderboard entry carries its own `public_profile` bool so
  the frontend knows which rows actually have a profile page to link to.

**Follow-up the same day:** `GET /v1/me/settings` gained `member_since`
(see the endpoint table above) once it became clear there was no way for
a user to see their own username/member-since/stats while
`public_profile` was off -- `handlePublicProfile` deliberately 404s while
private (that's the point of the flag), so it can't be the source for an
authenticated "this is MY profile" view. Settings already returns your
own account-identity fields, so `member_since` grew there instead of a
new one-off endpoint. Paired with a new frontend-only "Profile" tab (see
`../web/README.md`) that reads this plus the existing `GET
/v1/me/stats?range=all` -- no other backend change needed.

Tested with a 32-check functional suite against a real local Postgres +
this real compiled Go binary (not mocked): refresh rotation and reuse
rejection, CORS allow/deny by origin, settings toggle + public-profile
visibility transitions, per-device rate-limit capacity and independence
between two devices on the same account, and leaderboard ranking order
and rank numbers with a seeded second user.

## 1. Install Postgres (Homebrew)

```bash
brew install postgresql@16
brew services start postgresql@16

# create a role + database for Kikho
createuser keycount --pwprompt      # set the password to "keycount", or your own
createdb keycount --owner=keycount
```

If you used a different user/password/db name, update `DATABASE_URL`
below to match.

## 2. Configure

```bash
cd backend
cp .env.example .env
# edit .env: set DATABASE_URL to match step 1, and JWT_SECRET to
# `openssl rand -hex 32`
```

Go doesn't load `.env` files itself, so load it into your shell before
running the server:

```bash
set -a
source .env
set +a
```

(`source` respects the `#` comments in `.env.example`; the shorter
`export $(cat .env | xargs)` trick people often reach for does **not** --
it tries to export the comment text too and errors out. Alternatively
just `export DATABASE_URL=... JWT_SECRET=...` directly, one at a time.)

## 3. Run

```bash
go mod tidy   # first time only, downloads dependencies
go run .
```

Tables are created and updated automatically on startup by the
migrations in `migrations/` (see [Migrations](#migrations)).

You should see lines like:
```
migrations: database is at version 2
email: EMAIL_PROVIDER is console, so emails are printed to this log and NOT sent. Set EMAIL_PROVIDER=brevo for real sending.
Kikho backend listening on :8080 (...)
```

With the console provider, the verification and reset links appear in
this log, ready to copy into a browser.

## 4. Try it

```bash
# sign up, capture the token (username needs at least 3 characters)
curl -s -X POST localhost:8080/v1/auth/signup -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","username":"you","password":"a-real-password","accept_terms":true}'

# register a device, capture the device_token
curl -s -X POST localhost:8080/v1/agent/register-device \
  -H "Authorization: Bearer <token from signup>" -H "Content-Type: application/json" \
  -d '{"name":"my-macbook","platform":"darwin"}'

# push a fake bucket of activity
curl -s -X POST localhost:8080/v1/ingest/batch \
  -H "Authorization: Bearer <device_token>" -H "Content-Type: application/json" \
  -d '[{"bucket_start_ts": '"$(date +%s)"', "app_name": "VS Code", "keystrokes": 120, "backspaces": 5, "mouse_clicks": 8, "mouse_distance_px": 400}]'

# read your stats back
curl -s "localhost:8080/v1/me/stats?range=today" -H "Authorization: Bearer <token from signup>"
```

Re-posting the exact same bucket is a safe no-op (`"inserted":0`) — the
ingest endpoint is idempotent per `(user, bucket_start, device, app)`, so
a retried sync after a dropped connection can't double-count.

This has been run end-to-end (signup → register-device → ingest →
re-ingest → stats → auth-rejection checks) against a real local Postgres
during development, not just compiled.

## What's deliberately out of scope

- **`key_counts`** from the agent's local per-key tracking — intentionally
  never sent here, and never will be. See `../ROADMAP.md` and the PRIVACY
  NOTE at the top of `agent.py`.
- **Multi-instance rate limiting.** The ingest limiter (`ratelimit.go`) is
  in-memory per process -- fine for a single instance, but would
  under/over-count across a load-balanced deployment. Nothing in this repo
  runs more than one instance yet.
- **Device token rotation / expiry.** Only the user-facing access/refresh
  token pair rotates (2026-09-02). Device tokens from `register-device` are
  still a single long-lived opaque token with no rotation or expiry. Since
  2026-11 a user can switch one off by removing the device in Settings.
- **Multi-instance attempt limits.** The account limits (`authlimit.go`)
  are in memory too, with the same single-instance caveat as the ingest
  limiter above.

### 2026-09-07: per-day averages on `/v1/me/stats`

Frontend request: the Week/Month/All-time tabs wanted a "daily average"
next to the totals, but only averaged over days that actually have
activity, not the range's full calendar length -- e.g. 3 active days
inside a 30-day month range should average over 3, not 30.

`statsResponse` grew `active_days` (day count, a shared definition: any
day with nonzero keystrokes, clicks, OR active minutes) and
`avg_keystrokes` / `avg_clicks` / `avg_active_minutes` (the existing sums
divided by that count, 0 when active_days is 0 -- guarded so a brand new
user gets a clean 0 instead of a NaN/Inf from a 0/0 divide). One extra
`COUNT(*) FILTER (...)` on the same `daily_rollups` query `/v1/me/stats`
already ran -- no new query, no new endpoint.

Also the occasion for a frontend-only reshuffle of where the two streak
fields show up (current_streak off Week/Month/All-time entirely, onto
the Day view instead; longest_streak dropped from Week/Month, kept only
on All-time) -- no backend change for that part, see the web README's
matching note.

### 2026-09-11: friendships and friends-only leaderboards

Request/accept friendships (design doc section 4.4, previously deferred
-- see the now-removed out-of-scope bullet above). One `friendships` row
per pair, flipped from `pending` to `accepted` in place rather than
mirrored into a second row -- see the `friendships` table doc above for
the exact constraints that keep a pair from ending up in both states at
once.

New file `friends.go`: `handleSendFriendRequest`, `handleAcceptFriendRequest`,
`handleDeclineFriendRequest` (doubles as "cancel" for the requester --
same 409/404 semantics either direction), `handleRemoveFriend`, and
`handleListFriends` (three queries: friends, incoming requests, outgoing
requests). New routes are in the endpoint table above.

Both leaderboard endpoints gained a `scope` query param (`global`, the
default, or `friends`) via a shared `friendsScopeClause` SQL helper --
`friends` scope always includes the viewer themselves alongside their
accepted friends, so you can see your own rank on a friends-only board
even with just one friend.

Tested with a 27-check functional suite against a real local Postgres +
this real compiled Go binary (request/accept/decline/unfriend and both
leaderboard endpoints' scope filtering), plus a two-browser-context
Playwright run against the real frontend (see `../web/README.md`).

## Next: wire the agent to this

`agent.py` still only writes to its local SQLite file. To connect it, the
sync job would need to: call `/v1/agent/register-device` once (save the
device token, e.g. into the `settings` table), then periodically `SELECT
* FROM events_buffer WHERE synced = 0`, POST them here as `ingest_bucket`
objects (map `bucket_start_ts` from `bucket_start_ts`, `mouse_clicks` from
`mouse_clicks`, etc.), and mark rows `synced = 1` on a 200 response. Say
the word and I'll add that.
