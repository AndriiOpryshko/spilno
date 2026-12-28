# Changelog — web-navigation

> Written after the feature shipped, from PR #90, #98, #102 and the documents of this folder.

## web-navigation — one menu, one way to the settings, one search

**PRs:** #90, #98, #102. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** a header and a phone menu lead to every page a person may open, with links back and «Вийти». Settings and back office sit behind one entry, «Налаштування». «Пошук і команди» (⌘K) finds pages, protocols and documents by typing.

**Why:** a signed-in person could not get further without typing an address, and could not sign out.

**Operational notes:**

- Web app only: no API change, no migration, no setting.
- The search looks through the 100 newest protocols in the browser.

**Acceptance criteria:** 15, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).
