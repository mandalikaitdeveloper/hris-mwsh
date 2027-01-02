# Backend Security Review: CSV import, T1 (`csvfile`, `report`)

- Reviewed range: `bd96874..ecd75af`.
- Reviewer: the building session (claude-sonnet-5-6). The orchestrator session read the code again and gave the dispositions. The CODE review by another model family is a separate gate.
- Result: no must-fix finding. Gate closed.

| ID | Finding | Disposition |
|---|---|---|
| F1 | `Open` has no limit on the bytes | T3 limits the body to 1 MB before it (S06, BR27) |
| F2 | The unknown header names come from the file | T3 keeps at most 20 names of at most 60 characters and logs none (N12) |
| F3 | The limit of 64 KB is for one line, not for a quoted cell over several lines | T3 checks the length of each cell |
| F4 | A row with more cells than the header is not refused | T3 makes it a wrong row |
| F5 | A spreadsheet that splits at a comma can start a formula inside `a,=1` | accepted risk, low: it was so before. Quotes do not help, because that spreadsheet does not see the quote after a semicolon as the start of a cell. The help text names the right way to open the file |
| F6 | A binary file without a NUL byte fails at the header, not at the kind | accepted: the file is refused in both cases |

Checked without a finding: the escape of each cell and of the header (S18, fuzz test), the kind from the bytes (S19), no cell in an error (S03), no panic on random input, the cost of hostile files of 1 MB (at most 26 ms).
