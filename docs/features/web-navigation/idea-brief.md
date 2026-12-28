---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: S
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# Idea Brief — web-navigation

> Written after the feature shipped, from PR #90, #98, #102, their code and [association-onboarding](../association-onboarding/test-plan.md).

## 1. Raw idea

The owner's own words were not kept. The PRs retell them:

- PR #98: the owner asked for one entry near the sign-out that opens one settings area with tabs and one look.
- PR #102: the menu showed «Пошук і команди ⌘K» as a picture; the product owner tried to use it.

## 2. Problem

Pages outside an association had no menu and no way back. Inside an association the menu was hidden on phones. Nothing in
the app ended a session. Later the menu mixed daily work with settings, заявки and the оператор's section, each with a frame
of its own, and offered a search that did nothing.

## 3. Users

A член правління in daily work; an applicant with a заявка; the оператор; the ревізор, who only reads.

## 4. Why now

N/A - not recorded at the time. PR #98 and #102 answer the owner's requests; PR #90 names only the gaps.

## 5. Out of scope

- Server-side search of protocols: the existing list is enough for now (PR #102).
- Clearing what the browser keeps when a session ends any other way: left for a separate change (PR #90).

## 6. Status quo and alternatives

### Status quo
See §2: a person typed addresses, or used the browser's back button.

### Alternatives
N/A - not recorded at the time.

## 7. Strategic approaches

One approach per step is recorded; no comparison of three was made.

1. A header for pages outside an association, a menu button on phones, a sign-out (PR #90).
2. Daily work in the menu, everything else behind «Налаштування» (PR #98).
3. One window that finds pages, protocols and documents and starts a protocol (PR #102).

## 8. Multi-perspective feedback

N/A - not recorded at the time.

## 9. Trade-offs and edge cases

- A person accepted into an association while the page still remembers an empty list.
- Two windows of one person in two associations: the way back must not mix them.
- Sign-out on a slow network, or with the phone menu already closed.
- A search that failed must not say that nothing exists.
- A shortcut pressed on a Ukrainian keyboard layout, or over a window with typed values.

## 10. Risks

- Data of an ended session left on the screen: sign-out loads the sign-in page anew.
- A menu entry that leads to a refusal: links follow the person's role, the server still decides.

## 11. RICE — Claude proposed

N/A - not recorded at the time. **State**: proposed

## 12. Feasibility — Claude proposed

N/A - not recorded at the time. **State**: proposed

## 13. Recommendation

The three steps of §7, in that order. The second moved links that the first had put in the header.

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | «Назад» by the browser's history | rejected | would not work on a pasted address (code comment in PR #90) | - |
| 2 | Remember the association of the settings area in the session | rejected | two windows may hold two associations ([AC-04d](../association-onboarding/PRD.md)) | - |
| 3 | The «Збори» entry in the menu | rejected | no page stood behind it (PR #98) | a page for meetings |
| 4 | A text search of protocols on the server | parked | the 100 newest are searched in the browser | an association has more than 100 protocols |

## 15. Open questions

See [PRD §8](./PRD.md).

## 16. Source of truth

| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| which links a person sees | their session and the rosters they are on | data | the оператор, the board |
| the association to go back to | the address of the page | data | the person, by where they came from |

## 17. Repo reference

- **Bounded context**: web only; screens of `identity` and `governance`
- **Adjacent modules**: `apps/web/src/components/app-shell.tsx`, `apps/web/src/features/identity/shell/`, `apps/web/src/features/governance/command-search.tsx`
- **Sentinel error seeds**: none new

## 18. Legal and competence check

N/A - navigation decides nothing.

## Related

[PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [design system](../../design/design-system.md) · [Stage 1 screens](../../design/stage1-screens-spec.md) (BR-20, BR-23) · [association-onboarding test plan](../association-onboarding/test-plan.md)
