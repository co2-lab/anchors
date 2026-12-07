<!-- @anchors
  code: FLCDS
  updated_at: 2026-12-07
  layer: migra
-->
# FileCodes — every file a code of its own, of five characters

> **Code**: `FLCDS`

## Overview

A code always named a file: the spec carried its `code:`, and the code, the feature and the test only
`ref:`d it, so a file could be named only through its unit. The dependency chain needs every file to be
addressable, so format 7 gives every governed file a `code:` of its own, generated from its name and its
type, beside the `ref:` it keeps; and it widens the four-character codes a project kept from before the
default became five. This unit holds the pure part of that migration: what a four-character code
becomes, what a file's code is generated from, which file can carry the line, and where it goes.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| an old code | a four-character code | — | the migration, which widens only those |
| the taken codes | every code of the project, new ones included as they are made | — | the migration |
| a file | a scanned file with a path and its layer or kind | — | the scan |
| the content | any text | a binary | `CanCarryCode`, which refuses it |

## Effects

| Effect | Description |
| --- | --- |
| `FLCDS-B01` | `WidenedCode`: A four-character code becomes a five-character one that keeps it as the prefix and adds a letter of the unit's name; a taken code is never returned. |
| `FLCDS-B02` | `FileCodeName`: A file's code is generated from its name without the artifact suffixes (`.spec.md`, `.feature`, `.test`, `_test`) and extension, and its layer — or its kind when it has no layer —, so the files of one unit differ. |
| `FLCDS-B03` | `FileCode`: The file's code has five characters and is not one of the taken codes. |
| `FLCDS-B04` | `CanCarryCode`: A file can carry the line when it is text and its extension has a comment syntax — a Gherkin `.feature` included, which comments with `#` —; a binary, a JSON or an unknown type cannot. |
| `FLCDS-B05` | `WithHeaderCode`: The `code:` line goes right below the `@anchors` opener of an existing header, in the file's comment syntax; a file with no header gets one at the top, after a shebang when there is one. |
| `FLCDS-B06` | `AsRefWithOwnCode`: A header whose `code:` is its unit's has that line turned into `code: <own>` followed by `ref: <unit>`, in the header's own syntax; a file with no header, or with no such line, is returned as it was. |
| `FLCDS-B07` | `Renames`: The codes recorded in `anchors.renames.yaml` (`RenamesFile`) are read old → current, a code renamed twice resolving to the last one; a missing file is no rename. |
| `FLCDS-B08` | `WithHeaderDate`: The `updated_at` of the `@anchors` header is set to the day given; one outside the header, or a header without it, is left as it was. |
| `FLCDS-B09` | `FileCodeFor` gives a file its own code as the project does everywhere: from its name and type with its layer's module prefix, and, when its name is one the project calls generic, from its folders climbing while their codes are taken (`CFPCD-B05`); when every code it could take is taken it says so, and `check --fix`, `new` and `migrate` write none — a code in use is never written. (`FileCodeFor`) |

## Errors

none — every early return is normal flow: a file with no header, or a header with no such line, is returned as it was; a renames file that cannot be read is no rename (FLCDS-B07).
