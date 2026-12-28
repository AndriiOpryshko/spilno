---
retrospective: true
sources: ["PR #87", "PR #92", "PR #100"]
updated_at: "2026-12-28"
---

# Tracker - google-sign-in

> Written after the feature shipped, from PR #87, #92 and #100: every task was already merged when this file was created.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [GS1](./GS1-password-sign-in.md) | Sign the оператор in with a configured password | app | identity | Andrii Opryshko | L | - | AC-07, AC-08, AC-08b | done |
| [GS2](./GS2-harden-password.md) | Harden the password sign-in | app | identity | Andrii Opryshko | M | GS1 | AC-09, AC-10b, AC-13, AC-13b | done |
| [GS3](./GS3-password-form.md) | Add the password form | web | identity | Andrii Opryshko | M | GS1 | AC-07, AC-08, AC-08b | done |
| [GS4](./GS4-server-settings.md) | Pass the sign-in settings to the server safely | wiring | identity | Andrii Opryshko | S | - | AC-07 | done |
| [GS5](./GS5-google-provider.md) | Sign in with one allowed Google account | app | identity | Andrii Opryshko | L | GS1, GS2 | AC-01, AC-02, AC-05, AC-06, AC-09b, AC-10, AC-10b | done |
| [GS6](./GS6-storage-consent.md) | Let the allowed account hold the files under drive.file only | app | identity | Andrii Opryshko | S | GS5 | AC-11, AC-11b, AC-12 | done |
| [GS7](./GS7-privacy-policy.md) | Publish the privacy policy Google asks for | docs | identity | Andrii Opryshko | S | GS6 | AC-12 | done |
| [GS8](./GS8-admit-roster.md) | Admit the адміністратор and the roster, show «Немає доступу» to others | app | identity | Andrii Opryshko | L | GS5 | AC-03, AC-03b, AC-04, AC-04b | done |
| [GS9](./GS9-dev-sign-in-origin.md) | Refuse the development sign-in off the same machine | app | identity | Andrii Opryshko | M | GS8 | AC-10c | done |

**Total:** 9 tasks (1 wiring, 6 app, 1 web, 1 docs), all done. Estimates are sizes of the diff, not hours: see [_epic.md](./_epic.md).
