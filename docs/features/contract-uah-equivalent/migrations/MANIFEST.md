# Staged migrations — contract-uah-equivalent

| Order | Staged file | Depends on | Expand/contract phase |
|---|---|---|---|
| 1 | `NNNNN_add_contracts_uah_equivalent.sql` | live `00002` (`contracts`) | expand (nullable, final) |
| 2 | `NNNNN_create_association_funds.sql` (T137, live `00065`) | 1 | expand (new table) |
| 3 | `NNNNN_add_contracts_amount_period.sql` (T137, live `00066`) | 1 | expand (nullable, final) |

Promote with `mise run migrate:new add_contracts_uah_equivalent` and copy the body; then `mise run gen`.
