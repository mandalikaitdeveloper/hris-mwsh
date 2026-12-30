# Dashboard cards and KPI summaries

Use the floorplan "Overview" (`floorplans.md`). A summary of one module belongs above the records of that module.

## Choose content from the question of the role

| Question | Card |
|---|---|
| How many records need attention? | a count with its scope and a link to these records |
| Which one first? | a short list, ordered by the work, with the reason |
| How has this changed? | a trend with its unit, its period, and one sentence |

- Put the most important decision first. Keep that order on a phone.
- A metric needs a definition in the module docs: what counts, which period, which status. No definition, no card.
- Do not color a rise green by default. More open requests can be worse.

## Number and link agree

- The link carries the filters that made the number: period, division, status.
- Name the target: "Lihat 12 karyawan tanpa divisi".
- The same permission decides about the card, its data, and its link.
- A failed card shows its own error and "Coba Lagi". The other cards stay.
- Zero is a value. A missing value says why it is missing.

## Privacy

- A count over a very small group can reveal one person, for example the average salary of a division with one employee.
  The module design names the smallest group that a card shows, and the owner decides it.
- A card never compares two Companies (ADR 0008).

## Wireframe

Use the syntax of `../../design-board/references/wireframe.md`. The numbers are invented.

```wireframe
Ringkasan
Karyawan tanpa divisi: 12 | Impor berjalan: 1
Impor terakhir @table
Lihat 12 karyawan tanpa divisi @muted
```
