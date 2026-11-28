Task: add a Privacy Policy page and a Terms of Use page to the website, link them everywhere a user should see them, and record when a user accepted the terms at signup.

Context: the website is now live on the domain kikho.app (on Vercel). The backend is still on keycount.onrender.com and must stay there. The project will be renamed from KeyCount to Kikho in a separate task AFTER this one, so do not rename anything now and do not hardcode the product name or domain in the page text. Read the name and the contact email from web/src/content/siteConfig.ts (add fields there if needed) so the later rename only changes that one file.

Read first: ROADMAP.md, web/src/App.tsx, web/src/components/PublicFooter.tsx, web/src/components/AuthCard.tsx, web/src/content/siteConfig.ts, the help articles in web/src/content/help/articles (especially is-this-a-keylogger.ts, faq-what-typed.ts and delete-my-data.ts), backend/accounts.go, backend/auth.go and backend/migrations/.

Do not commit anything. Work on the current branch and leave the changes uncommitted.

1. Verify before writing. The draft policy at the bottom makes claims about what the app collects. Check each one against the real code and tell me if any claim is wrong or missing. Specifically check: what the Tauri agent sends (tauri/src-tauri/src/sync.rs), that per-key counts never leave the computer, that no window titles are sent, what the backend stores in the tables in migrations 00001 and 00002, whether the backend logs or stores IP addresses anywhere (backend/clientip.go, the rate limiter and the LOG_CLIENT_IP setting), what delete account really removes, and whether the Python agent (agent.py) sends anything different. Fix the draft text to match the code. Do not claim anything the code does not do.

2. Pages. Create two new public routes, /privacy and /terms, in the same style as the existing public pages (FeaturesPage and the help articles are good references). Keep the text in web/src/content/legal/ as typed content files so it is easy to edit, with a "Last updated" date taken from one place. Add the routes to App.tsx. Make sure vercel routing serves /privacy and /terms on a direct visit or refresh (check how the other routes such as /features and /help are handled and follow the same approach).

3. Links.
   - PublicFooter: add Privacy and Terms links.
   - Signup form (AuthCard): add a required checkbox "I agree to the Terms of Use and Privacy Policy" with both links opening in a new tab. The signup button stays disabled until it is ticked. Login does not need it.
   - Account settings: add Privacy and Terms links near the delete account section.
   - Help center: link to /privacy from is-this-a-keylogger and faq-what-typed, and link to the delete account steps from the Privacy page.
   - The Tauri agent also has a sign up screen. Add one short line there with the same agreement, or tell me where signup happens so I can decide.

4. Backend. Add a new migration (00003, never edit 00001 or 00002) that adds a nullable terms_accepted_at TIMESTAMPTZ and terms_version TEXT to users. Existing users stay NULL. Signup must reject a request that does not say terms were accepted, and store the time and version. The version is a simple string such as "2026-11-26" kept in one constant. Make sure the agent signup path still works (either it sends the acceptance flag too or the backend handles it clearly), so old installed agents are not broken: tell me what happens when an old agent signs up without the flag and recommend the safest behaviour. Add tests that cover signup with and without acceptance, and that the migration applies cleanly on an empty database and on one that already has the baseline.

5. Existing users. Do not block them. Just tell me whether you recommend a one-time "we added a Privacy Policy and Terms" banner and how much work it would be.

Rules:
- Plain, short language in the page text. No long dashes. No marketing tone.
- Keep the placeholders [CONTACT_EMAIL], [COUNTRY] and [DATE] visible in the content and list them for me at the end so I can fill them in. Do not invent a contact email or country. (I plan to use hello@kikho.app for the contact email once email forwarding is set up, but leave the placeholder until I confirm.)
- Run the web type check and build, and the Go tests.

When you finish, list exactly which files are new, which are changed and which are removed. Call out as its own line anything that needs a restart (backend, web dev server, agent). Call out as its own line anything that must be done on Render or Vercel before deploy, for example running the new migration.

The draft text to use as the starting point follows.

### Privacy Policy

**Last updated: [DATE]**

[NAME] is a small project that counts how much you type and click, and shows the totals on a dashboard. This page explains what it collects and what it does not.

**What we never collect**

- What you type. We count keys. We never record which words, passwords or messages you typed.
- Screenshots, screen content, window titles, or files.
- The per-key breakdown (how many times each individual key was pressed). It stays in a database on your own computer and is never sent to our server.

**What the app on your computer sends to our server**

Once a minute, for each app you used, the app sends only numbers: how many keystrokes, backspaces and clicks, and how far the mouse moved. Each set of numbers comes with the app name (for example "Chrome" or "VS Code") and the minute it happened. From these we calculate your daily totals, active minutes and streaks.

**What we store about your account**

- Email address, username and a hashed password. We never store your password itself.
- The date you joined.
- Your devices: a name, the platform (Windows or macOS) and when it was last seen.
- Login sessions and one-time email links, stored only as hashes.
- Your profile visibility setting (private by default).

**Who can see your data**

- Only you, by default.
- Your accepted friends can see your stats.
- Leaderboards show your username and totals.
- If you turn on a public profile, anyone with the link can see your username, join date, all-time totals, streaks and a daily activity calendar. It never shows per-app or per-key data.

**Services we use**

- Render hosts the server and the database.
- Vercel hosts the website.
- Brevo sends our emails (verification, password reset and account notices). It receives your email address and the email content.
- GitHub hosts the downloads.

We do not sell your data and we do not show ads.

**Cookies and local storage**

The website keeps your login session in your browser so you stay signed in. We do not use advertising or tracking cookies.

**How long we keep data**

We keep your data until you delete your account. Deleting your account (Account settings) permanently removes your account, devices, activity, streaks, friendships and sessions from our database. Backups, if any, may keep copies for a short time. The data on your own computer stays there until you uninstall the app and delete its folder.

**Your choices**

- You can quit or uninstall the app at any time. Tracking stops straight away.
- You can change your email and password, and delete your account, from Account settings.
- You can ask for a copy of your data or ask us a question at [CONTACT_EMAIL].

**Security**

Passwords are hashed. Tokens are stored as hashes. Traffic uses HTTPS. No service is perfectly secure, so please use a password you do not use anywhere else.

**Children**

[NAME] is not meant for children under 13.

**Changes**

If we change this policy in a meaningful way, we will update the date above and, for big changes, tell you by email or on the site.

**Contact**

[CONTACT_EMAIL]

### Terms of Use

**Last updated: [DATE]**

By creating an account or using [NAME], you agree to these terms.

1. **What it is.** [NAME] is a free, hobby-scale tool that counts typing and clicking activity and shows stats. It is provided "as is", with no promise that it will always be available or free of mistakes.
2. **Your account.** Give a real email address and keep your password private. You are responsible for what happens under your account. You must be at least 13.
3. **Your computer.** You install the app on your own computer and choose to run it. Only run it on computers you own or have permission to use.
4. **Fair use.** Do not fake your stats (for example with macros or scripts that send fake keystrokes), attack or overload the service, try to access other people's data, or use offensive usernames. We may remove cheated stats, change usernames or close accounts that break these rules.
5. **Your data.** Your stats belong to you. You allow us to store and show them as described in the Privacy Policy.
6. **Changes and ending.** We may change, pause or shut down the service, or change these terms. We will try to give notice for big changes. You can stop using it and delete your account at any time.
7. **No guarantees.** To the extent the law allows, we are not responsible for lost data, downtime, or any damage from using the app. Keep your own backups of anything important.
8. **Governing law.** These terms follow the laws of [COUNTRY].
9. **Contact.** [CONTACT_EMAIL]
