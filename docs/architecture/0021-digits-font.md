# 0021 A second font for digits

Status: Accepted 2026-12-31 (owner). Built 2026-12-31.

## Context

DS-T02 asks for digits of one width, so that amounts line up in a column. Poppins has none. Measured in Chromium 156 at 40 px:
`1111111111` is 128 px wide and `8888888888` is 252 px, also with `tabular-nums` and `"tnum"`. A column of salaries does not
line up, and a reader misses a digit.

| Option | Result |
|---|---|
| A. Poppins only | Amounts do not line up |
| B. Inter for the ten digits only, where `tabular-nums` is set | `1.111.111` and `8.888.888` are both 198.4 px (measured). Letters stay Poppins |
| C. Another font for everything | A new look of the whole product |

## Decision

**B**. `styles.css` declares the second font with `unicode-range: U+30-39`, and `font-mono` uses it. The file comes from the
app itself. A subset with ten digits keeps it small; the full Latin file has 23 KB.

## Consequences

- DS-T01 then says: Poppins for text, and the digits font for numbers in a column.
- A number in a column carries `font-mono tabular-nums` (DS-T02). A number inside a sentence stays Poppins.

## Revisit when

- The brand changes its font.
