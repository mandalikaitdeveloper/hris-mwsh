# Component map

From a design concept to its component. A part that is missing is built with the first screen that needs it
(`frontend-ui`). Shared parts live in `packages/ui/src/components/`. The shell lives in `src/components/layout/` of each
app.

## Page and layout

| Concept | Component | Note |
|---|---|---|
| HR: sidebar, top bar, Company switcher, menu search | `apps/hr-web/src/components/layout/` | DS-HR01 to DS-HR06 |
| EMP: app frame, strips for network and version, install hint | `apps/employee-web/src/components/layout/` | DS-EMP01 to DS-EMP10 |
| Page header | `h1`, description, actions | DS-F02 |
| Object page header, section, back link | object page parts in the layout folder of `hr-web` | sticky header |
| Tabs, anchors | `Tabs`, or links to a section id | active tab in the URL |
| Steps | `Stepper` | wizard |
| Section | `Card` with a title | one form or table |

## List

| Concept | Component | Note |
|---|---|---|
| Filter row | `Input`, `Select`, combobox, date range | `h-9` |
| Data table, columns, pinning | `DataTable` (TanStack Table 9) | HR |
| Small fixed table | `Table` parts | |
| Toolbar | the list toolbar of `packages/ui` | DS-B02 |
| Row menu | `DropdownMenu` | |
| Status | `StatusBadge` with `<feature>.labels.ts` | FU07 |
| Rows on a phone | a list of links or cards | EMP |
| First load | `Skeleton` in the shape of the table | |

## Form

| Concept | Component |
|---|---|
| Form, field, error text | the form fields of `packages/ui` with React Hook Form (`frontend-forms`) |
| Create or edit | `Sheet` or an object page |
| Choice of another module | the reference combobox (`rbac`) |
| File | hidden input and `Button` (`file-upload`) |
| Label and value | `InfoField` |

## Messages

| Concept | Component |
|---|---|
| Toast | `toast` of `@hris/ui/toaster` |
| Strip, banner | `Alert` |
| Decision | `AlertDialog` |
| Result list, filter dialog | `Dialog` |
| Hint of an icon | `Tooltip`, never `title` |
| Progress | `Progress` with a label |
| Icon | `lucide-react`, 16px; decorative ones are `aria-hidden` |

A concept without a row follows DS-N04. Never add a UI kit, and never build a shared part inside a feature.
