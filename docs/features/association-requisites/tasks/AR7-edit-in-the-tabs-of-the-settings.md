---
id: AR7
title: "Edit the requisites and the fund in the tabs of the settings"
layer: ui
ao_layer: web
context: finance
deps: [AR3, AR6]
acs: [AC-01, AC-02, AC-04, AC-06, AC-07, AC-09, AC-11, AC-12, AC-15, AC-19]
adrs: ["0009", "0008"]
errors: []
files_hint: ["apps/web/src/features/finance/fund-form.tsx", "apps/web/src/features/finance/document-field.tsx", "apps/web/src/features/identity/association/requisites-form.tsx", "apps/web/src/features/identity/association/record-form.tsx", "apps/web/src/routes/o.$associationId.settings.tsx", "apps/web/src/components/ui/tabs.tsx", "apps/web/src/features/identity/storage/storage-line.tsx"]
est: L
owner: "Andrii Opryshko"
status: done
commits: ["0d7be7a", "d740135", "4c55e57", "0447892", "2632a70", "9c9ca04"]
---

# AR7 - Edit the requisites and the fund in the tabs of the settings

## Why

The board enters the values itself; the owner asked for tabs and flags after the first trial. Satisfies AC-01, AC-02, AC-04, AC-06, AC-07, AC-09, AC-11, AC-12, AC-15, AC-19 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- The two forms on one `RecordForm`, which keeps only what the person changed.
- A picker of library documents; sums typed in hryvnias, sent in kopiyky.
- Tabs in the address, every panel mounted; the storage consent returns to its page.
- A question before a flag clears values.

Commits: `0d7be7a`, `d740135`, `4c55e57`, `0447892`, `2632a70`, `9c9ca04`.

## Definition of Done

- [x] `self-hosted.test.tsx`, «the requisites and the fund in the settings» and «the settings of a self-hosted installation».
- [x] Stories of `fund-form`, `requisites-form` and `tabs`; the return from the consent: `storage-line.test.tsx`.

## Notes

Review of 4c55e57 after the merge: a flag ticked and unticked hid a company somebody else saved and the next save erased it (0447892, 9c9ca04); the tab jumped after a browser Back (2632a70).
