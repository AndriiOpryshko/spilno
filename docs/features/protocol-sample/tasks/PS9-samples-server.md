---
id: PS9
title: "Give samples three texts and propose by them"
layer: ports
ao_layer: http
context: governance
deps: [PS4, PS5]
acs: [AC-04, AC-05, AC-13, AC-14, AC-16, AC-18, AC-19, AC-20, AC-21]
adrs: ["0025"]
errors: [governance.template_conflict, governance.template_limit_reached, governance.sample_facts_unconfirmed]
files_hint: [services/core/internal/governance/app/templates.go, services/core/internal/governance/app/proposals.go, services/core/internal/governance/domain/decision_template.go, services/core/internal/governance/domain/typed_facts.go, services/core/internal/governance/adapters/gemini/]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS9 - Give samples three texts and propose by them

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 4a. Three texts on a template, the search for names, the request and instruction of the model, `previewSample` with its exception for the ревізор, several samples in `addAgendaItem`.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Templates saved before give the same request as before [`TestWriterSendsASampleAsData`, `TestSampleMigrationKeepsTemplates`]
- [x] A variable left in an answer is «___» and reported [`TestAVariableLeftInAnAnswerIsReported`]
- [x] Several samples give as many items or none [`TestAddItemsFromSamples`]
- [ ] `mise run test` green
