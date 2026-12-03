# Review report: contracts still without a hryvnia equivalent

- Feature: `listContracts?uah_equivalent=missing`, issue #70, PR #71 (merged as `4c8ea59`, 2026-12-01).
- Worktree: `.claude/worktrees/contracts-missing-uah` (`claude --worktree`), branch `feat/finance-contracts-missing-uah`.
- No PRD: the acceptance criteria AC-1…AC-5 live in issue #70.
- **Verdict: PASS.** Two code-review findings were fixed before the merge. The security review ran after
  the merge and found nothing.

## 1. Code review (`/code-review`, high), before the merge

Ran in the feature session on the branch head. It found no blockers and three nits. Two of them were fixed in
separate commits, and each commit body says which finding it closes:

| # | Finding | Severity | Fix |
|---|---------|----------|-----|
| 1 | The AC-4 isolation test passed because of the listing query's own `association_id` filter, so dropping the `contracts` RLS policy would go unnoticed. | nit (test gap, touches rule S1) | `1359725`: the test also reads rows without an equivalent under association A with no association filter and expects only A's row. |
| 2 | The handler treated any `uah_equivalent` value other than `missing` as no filter. Only the request validator stood between a typo and the full list (fail-open). | nit | `fb25840`: the handler answers `422 /query/uah_equivalent` itself, before any read. `handler_test.go` calls it without the validator. |
| 3 | A partial index for the filter. | nit, deferred | Only once an association holds many contracts, in a separate `CREATE INDEX CONCURRENTLY` file. |

## 2. Security review (project `/security-review`, rules S1–S5), after the merge

PR #71 was merged with `/security-review` still unchecked in its Checks. The project review then ran in a clean
context over `4c8ea59^1...4c8ea59^2`. Full report: [`_review/security-2026-12-01.md`](_review/security-2026-12-01.md).

**SECURITY: PASS**, no findings.

- **S1, cross-association leak:** pass. Reads run inside the guard's `db.InAssociation`. The new predicate is
  ANDed after `association_id`. After finding 1 above, the test proves RLS on its own.
- **S2, authorization order:** pass. Membership is checked before validation and before any read, and
  `403 identity.not_current_member` is tested for the new parameter.
- **S3, secrets and PII:** pass. The 422 carries a fixed pointer and a fixed detail and does not echo the value.
  The PR adds no log line.
- **S4, outbound calls, and S5, files:** do not apply.

Finding 1 is the custom rule S1 working: the generic review pass would not have asked whether the test proves
the RLS policy or only the `WHERE` clause.

## 3. Checks on the merged head (`fb25840`, from PR #71)

`mise run lint` passed with 0 issues. `mise run test`: Go all `ok`, Vitest 447/447, story tests 97/97 (a cold-start flake
passed on rerun). `mise run e2e`: 39 passed, against the worktree's own API port and database. CI `core`, `web`, `e2e`
and `mcp` are required checks on `main`.

## 4. Human gates and the guards before more autonomy

Where a person decides in this loop:

1. **Scope and acceptance criteria.** The person picked the feature and approved AC-1…AC-5 in the issue. The
   agent proposed them.
2. **Reading every diff.** `/diff` before each commit, then the PR diff before `gh pr ready`.
3. **Ready and merge.** `gh pr create --draft` is allowed. `gh pr merge` and `gh pr close` always ask. `main` is
   branch-protected: PR only, required CI, up-to-date branch, `enforce_admins`, so the person merges on GitHub.
4. **Destructive cleanup.** Removing worktrees and branches with unmerged or uncommitted work is a person's call.
   The auto-mode classifier refused the agent's bulk `git worktree remove --force`.

What broke this time: the merge happened with `/security-review` unchecked in the PR body. A human gate that
depends on reading a checkbox gets skipped.

Guards to make mandatory before giving the agent more autonomy, such as auto-merge or `@claude` on the platform:

- **Security review as a CI check.** A required status that fails when `_review/security-*.md` for the head
  commit is missing or says `BLOCK`, instead of a checkbox in the PR body.
- **Fail-closed hooks.** `block-main-push.sh` matches `main` inside other branch names and does not catch a bare
  `git push` on `main`. Narrow the hook to a `main` refspec and to a bare push on `main`, and keep branch
  protection as the real wall.
- **Secret scanning and gosec in CI**, alongside the LLM review, not replaced by it.
- **A bounded write scope** for an autonomous agent: no `.claude/settings*.json`, `.github/workflows/` or migrations
  without a person's review (CODEOWNERS on those paths).
- **Reversible-only actions by default.** Merge, close, release tags and `--force` stay behind `ask`/`deny`. A
  release ships only through the `chore(release)` PR that `release.yml` tags.
