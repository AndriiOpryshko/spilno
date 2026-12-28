---
id: DL9
title: "Show the file beside its card"
layer: ui
ao_layer: web
context: web
deps: [DL8]
acs: [AC-16]
adrs: ["0019", "0005"]
errors: []
files_hint: [apps/web/src/features/governance/documents/document-preview.tsx, apps/web/src/features/governance/documents/document-screen.tsx]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL9 - Show the file beside its card

> Written after the feature shipped, from PR #95 and its commits: `e5778e2`, `07f656f`, `7702e73`, `0073a63`, `639adb8`.

## Why

Serves AC-16 of the [PRD](../PRD.md); [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md), [ADR-0005](../../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md).

## What

The bytes are shown from a `blob:` URL. The follow-ups say when a browser has no PDF viewer, open a PDF without thumbnails and toolbar, and keep the preview as tall as the window beside the scrolling fields.

## Definition of Done

- [x] PDF, image, failure and retry: `documents.test.tsx`, «the document beside the card»
- [x] The preview stays in the window: `us14-document-library.spec.ts`
