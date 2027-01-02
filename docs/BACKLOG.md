# facorreia.com: backlog

UI/UX work that is not done. IDs are stable: never renumber. Move a finished item to a **Done** section at the end, with its pull request.

## UI/UX audit (2027-01-02)

Measured against the UI rules in this repo's agent files (`8b39a19` on `main`). Code was read and public pages and stored screenshots were looked at; phone widths were checked in a desktop browser. Order: what blocks use or access first, then what people see, then tokens. This repo has no design document. Four code comments still describe looks the rules no longer allow (the "Live" dot, and three cards in one row); they change together with their item.

| Rule | Web |
| --- | --- |
| Tokens only | partly |
| No starter-kit look | pass |
| Stop boxing everything | pass |
| Cut badge and icon noise | partly |
| Typography discipline | partly |
| Tight, specific copy | pass |
| No gratuitous gamification | pass |
| Contrast | **no** |
| Customize primitives | partly |
| Layout and responsive range | **no** |
| Full state coverage | partly |
| Semantics and accessibility | partly |
| Task-first navigation | pass |

**Not verified visually:**

- The live site was measured, which runs the deployed build and may differ from the worktree HEAD.
- Bookmarks with notes: the live site has none, so only the empty library (search, sort, one chip, the empty message) was seen; rows, category counts, the graph and note pages come from the source.
- Dark theme on the 28 project and post pages added in the second pass (light only); dark was measured on 27 pages.
- Proposal form after sending: error alert, success panel, server failure and double click (no form was submitted).
- Admin dashboard and post editor (behind sign-in); the sign-in page was loaded but not used.
- Widths between 640 and 1279 px, including the desktop navigation bar from 900 px where eight links share one pill.
- Snake game while playing and its game-over overlay; the traffic globe failure message.
- Lists of 500 or more items, and text at browser zoom other than the 640 px equivalent.
- Double send of the proposal form and out-of-order bookmark search results: read from the vendored htmx default (queue first), not reproduced.
- Keyboard tab order was read from the source, not walked key by key; only the focus styles of sampled controls were measured.

### UIX-001 · Wrap long links and words so text is not cut off on phones · S

On /terms/norviq a source link in the terms runs off the right edge and is cut off at every width under about 460 px, so most phones lose part of the sentence. A link in one blog post is cut off up to 360 px, and the word HermesVault in two page titles loses 4 to 5 px at 320 px. Nothing scrolls, because html, body and main hide horizontal overflow. Rule: Layout and responsive range. Severity: blocks use or access.

**Evidence:** `ui/pages/legal.templ:33`, `internal/model/legal.go:85`, `ui/pages/blog_post.templ:27`, `ui/pages/project_detail.templ:26`, `assets/css/input.css:121`.

**Done when:** At 320 px no text extends past the viewport on /terms/norviq, /blog/homepage-k8s-forgejo, /blog/hermes-ios-app-core and /projects/hermesvault-backend (measure each text node's right edge, not scrollWidth).

### UIX-002 · Raise error text, category counts and the search placeholder to 4.5:1 · S

In the light theme the red error message sits on its own red tint at 3.9:1, the note count inside each bookmark category chip is 2.55:1 (3.48:1 in dark), and the bookmark search placeholder measures 3.62:1 on the live page. All are small text that needs 4.5:1. Rule: Contrast. Severity: blocks use or access.

**Evidence:** `ui/pages/proposal.templ:29`, `ui/pages/login.templ:11`, `ui/pages/bookmarks.templ:148`, `ui/pages/bookmarks.templ:87`.

**Done when:** Error text, chip counts and placeholder text each measure at least 4.5:1 against their own background in light and dark.

### UIX-003 · Give outlined buttons and filter chips a border that clears 3:1 · S

Every secondary button is an outline drawn with the hairline divider colour, which measures 1.26:1 on the page in light and 1.30:1 in dark. The stylesheet already says this colour is too faint to show where a control is, and uses a stronger one for text fields only. Rule: Contrast. Severity: blocks use or access.

**Evidence:** `assets/css/input.css:178`, `assets/css/input.css:73`, `ui/pages/home.templ:36`, `ui/pages/bookmarks.templ:129`.

**Done when:** The border of .btn and of the bookmark chips measures at least 3:1 against the page in both themes.

### UIX-004 · Make keyboard focus visible on bookmark filters, project cards and form fields · M

The bookmark search field and sort menu remove the outline and only change the border, which in light goes from 3.87:1 to a fainter 2.67:1; the category chips are hidden radios with no focus style, and the Library and Graph buttons show the selected one by colour only. Project cards and the proposal and sign-in fields use the raw ring colour, 2.6:1 on the light page, where the shared outline is mixed darker on purpose. Rule: Semantics and accessibility. Severity: visible.

**Evidence:** `ui/pages/bookmarks.templ:96`, `ui/pages/bookmarks.templ:127`, `ui/pages/bookmarks.templ:70`, `assets/css/input.css:271`, `ui/pages/proposal.templ:34`. 21 matches: `git grep -nP 'outline-none|solid var\(--ring\)' -- '*.templ' assets/css/input.css`.

**Done when:** Tabbing through the bookmark search, sort and chips, a project card, and a proposal field shows an indicator of at least 3:1 in light and dark, and the view toggle reports its selected state (aria-pressed or tabs).

### UIX-005 · Make the legal, support and traffic links at least 24 px tall · S

The document links on the support pages, the footer links of every legal page and of the Norviq page, and the page links in the traffic list measure 20 to 21 px tall at 320 and 640 px. Every other link on the site is given a 44 px row. Rule: Semantics and accessibility. Severity: visible.

**Evidence:** `ui/pages/legal.templ:40`, `ui/pages/legal.templ:74`, `ui/pages/project_norviq.templ:110`, `ui/pages/stats.templ:79`.

**Done when:** At 320 px no link on /support/*, /privacy/*, /terms/*, /projects/norviq or /stats measures under 24 px in either direction.

### UIX-006 · Tell the sender when the proposal request fails, and block a second send · M

The site tells htmx to ignore every 4xx and 5xx response, and the proposal handler answers a failed save with a bare 500, so the form just sits there with no message; a dropped connection does the same. Nothing disables the button while a request is in flight: the vendored htmx queues a second click and sends it after the first, which saves the request twice. Rule: Full state coverage. Severity: visible.

**Evidence:** `ui/layouts/base.templ:59`, `internal/handler/proposal.go:84`, `ui/pages/proposal.templ:78`, `ui/pages/proposal.templ:21`.

**Done when:** With the server returning 500, or offline, the form shows an error and keeps what was typed; the send button is disabled from click until the response.

### UIX-007 · Handle a failed load in the bookmarks graph, search and "show more" · S

If the graph script or its data fails to load, "Loading graph…" stays for good and the button cannot retry, because the started flag is set before the download and nothing catches the error. A failed search or "Show more" request changes nothing on screen, and on a slow connection the search can show results for an earlier word: with no hx-sync the vendored htmx queues one request behind the one in flight and drops the rest. Rule: Full state coverage. Severity: visible.

**Evidence:** `ui/pages/bookmarks.templ:175`, `ui/pages/bookmarks.templ:180`, `ui/pages/bookmarks.templ:91`, `ui/pages/bookmarks.templ:297`.

**Done when:** With /api/graph or /bookmarks returning 500, the page shows an error with a way to try again instead of the loading text or no change; typing quickly on a throttled connection ends with results for the text in the field.

### UIX-008 · Remove the static green "Live" dot from the project list · S

Each live product on /projects carries a green dot beside the word Live. The dot comes from a fixed status string, not from a check that the product is up, and the row already shows the website or store link. Rule: Cut badge and icon noise. Severity: visible.

**Evidence:** `ui/modules/project_list.templ:74`, `assets/css/input.css:297`, `assets/css/input.css:286`.

**Done when:** /projects shows no coloured dot beside a status word, or the dot is driven by a real health check.

### UIX-009 · Break up the row of three identical project cards on the home page · M

With three featured projects the home page lays them out as three equal cards in one row from 768 px up, each with the same shot, icon, title, three bullets and links. Rule: Layout and responsive range. Severity: visible.

**Evidence:** `ui/modules/project_cards.templ:28`, `ui/modules/project_cards.templ:12`.

**Done when:** The featured section on home no longer renders as three equal-width cards in one row at desktop width.

### UIX-010 · Draw the bookmarks graph and the Snake board from the theme tokens · M

The bookmarks graph is a fixed near-black purple scene with violet labels in both themes, its hover label is set in monospace, and the Snake board paints with stock Tailwind red and blue. None of these colours exist in the site's palette, and the graph stays dark on the light page. Rule: Tokens only. Severity: visible.

**Evidence:** `ui/pages/bookmarks.templ:160`, `ui/pages/bookmarks.templ:166`, `ui/pages/bookmarks.templ:217`, `ui/pages/play.templ:74`, `ui/pages/play.templ:77`. 10 matches: `git grep -nP '#[0-9a-fA-F]{6}\b' -- ui/pages/bookmarks.templ ui/pages/play.templ`.

**Done when:** That git grep returns nothing: both canvases read their colours from the CSS variables, as the traffic globe already does, and the hover label uses the sans font.

### UIX-011 · Bring the sign-in and post editor pages onto the shared styles · S

The sign-in page and the post editor still use Title Case headings and buttons, bold instead of the semibold used everywhere else, a hand-built button and container instead of .btn and .page, and fields shorter than the 44 px used on the proposal form. Rule: Typography discipline. Severity: tokens and consistency.

**Evidence:** `ui/pages/login.templ:9`, `ui/pages/login.templ:22`, `ui/pages/blog_editor.templ:14`, `ui/pages/blog_editor.templ:60`, `ui/pages/blog_editor.templ:10`. 8 matches: `git grep -nP 'font-bold|Admin Login|Sign In|"(Edit|New|Create) Post"|Save Changes' -- ui/pages/login.templ ui/pages/blog_editor.templ`.

**Done when:** That git grep returns nothing, and both pages use .page, .btn and min-h-11 fields.

### UIX-012 · Replace the stock shadcn red and the stock typography greys · S

The destructive colour is the unchanged shadcn default in both themes while every other token was tuned toward the wordmark's amber, and post and note bodies load the stock neutral typography palette for quotes, code, rules and table lines. Rule: Customize primitives. Severity: tokens and consistency.

**Evidence:** `assets/css/input.css:69`, `assets/css/input.css:103`, `ui/pages/blog_post.templ:27`, `ui/pages/bookmark_post.templ:26`. 4 matches: `git grep -nP 'prose-neutral|--destructive: oklch\((0\.577 0\.245 27\.325|0\.704 0\.191 22\.216)\)' -- '*.templ' assets/css/input.css`.

**Done when:** The destructive token is a value chosen for this palette (and passes 4.5:1 on its tint), and the prose colours come from the site's own tokens.

### UIX-013 · Make CI enforce the UI rules · M

The build and CI do not catch most of these rules yet, so they come back. Rule: self-check. Severity: tokens and consistency.

**Done when:** the default Tailwind palette is switched off (`--color-*: initial;` in the `@theme` block), and CI runs axe on the main pages in every theme the app has, with no contrast or target-size failure.

