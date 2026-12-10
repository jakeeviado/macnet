## MACnet Heuristic Signals

## How to read this

- **ID:** `F` means it looks at a single file. `G` means it looks at the changes in a Git commit or branch.
- **Needs:** what the check has to look at.
  - **This file:** the contents of one file.
  - **Changed lines:** only the lines that were added in the change.
  - **Rest of the project:** the existing code, used as a point of comparison (its style, its list of libraries, how things are named).
  - **Project history:** the record of past commits. Not available if only part of the history was downloaded.
  - **Author's past work:** earlier code by the same person. Meant for assessments only.
- **Type:** what kind of thing it measures.
  - **Names & words:** the names and vocabulary used in the code.
  - **Style:** formatting and comments.
  - **Code shape:** how the code is built.
  - **Tools used:** signs that an AI tool was involved, or that more than one person wrote it.
  - **Libraries:** what the code imports and depends on.
  - **How it was made:** how the change came together over time.
- **Profile:** `loose` runs the checks that only need the file, the changed lines, or a quick look at the project. `strict` adds the rest.
- **Status:** **Working** means it's built and running. **Coming soon** means it's planned for the near future. **Maybe later** means it's a minor check or a possible add-on for the model. **On hold** means it's only useful as background information, or it will probably be dropped.

Checks on changed lines are **advice only**. They show up in the report as hints for the reviewer, and they never fail a build.

---

## File checks

All of these are working in the `loose` profile and also feed the trained model.

| ID  | Check                        | What it looks for                              | Type          |
| :-: | :--------------------------- | :--------------------------------------------- | :-----------: |
| F1  | `comment_density`            | How many comments there are compared to code   | Style         |
| F2  | `generic_naming`             | Vague names like `temp` or `data`              | Names & words |
| F3  | `repetitive_patterns`        | The same lines repeated within a file          | Code shape    |
| F4  | `code_complexity`            | How much branching and decision-making there is | Code shape   |
| F5  | `formatting_consistency`     | Indentation that is unusually even             | Style         |
| F6  | `comment_redundancy`         | Comments that just repeat the code next to them | Style        |
| F7  | `emoji_sentiment`            | Casual emojis                                  | Style         |
| F8  | `identifier_order`           | Names lined up in perfect alphabetical order   | Names & words |
| F9  | `defensive_ratio`            | More error handling than actual work           | Code shape    |

## Change checks (Git)

| ID  | Check                        | What it looks for                                                        | Type           | Needs                 | Profile | Status      |
| :-: | :--------------------------- | :----------------------------------------------------------------------- | :------------: | :-------------------: | :-----: | :---------: |
| G1  | `tool_artifacts`             | Files or headers left behind by AI tools, like `CLAUDE.md` or `.cursorrules` | Tools used | Changed lines         | loose   | Coming soon |
| G2  | `hallucinated_imports`       | Libraries the code uses that aren't in the project's list, or libraries listed that nothing uses | Libraries | Changed lines | loose | Coming soon |
| G3  | `provenance_asymmetry`       | A big gap in scores between files in the same change                     | Tools used     | Changed lines         | loose   | Coming soon |
| G4  | `docstring_uniformity`       | New functions that are all neatly documented while the rest of the file is not | Style    | Changed lines         | loose   | Maybe later |
| G5  | `message_diff_mismatch`      | A commit message that doesn't match how big the change really is         | How it was made | Changed lines        | loose   | On hold     |
| G6  | `scope_spread`               | One commit touching many unrelated areas in the same way                 | Code shape     | Changed lines         | loose   | On hold     |
| G7  | `test_mirroring`             | Tests that copy the code one-to-one and skip unusual cases               | Code shape     | Changed lines         | loose   | Maybe later |
| G8  | `vocabulary_drift`           | New code that uses a different word for something the project already has a name for | Names & words | Rest of the project | loose | Coming soon |
| G9  | `style_drift`                | Indentation that differs from file to file within the change             | Style          | Changed lines         | strict  | Working     |
| G10 | `naming_convention_mismatch` | `camelCase` names in a `snake_case` project, or the other way around     | Names & words  | Rest of the project   | loose   | Maybe later |
| G11 | `comment_style_delta`        | Comment amount and punctuation that don't match the rest of the project  | Style          | Rest of the project   | strict  | Maybe later |
| G12 | `defensive_delta`            | New code with much more (or less) error handling than the rest of the project | Code shape | Rest of the project  | strict  | Maybe later |
| G13 | `dependency_idiom`           | A new library added for something the project already handles            | Libraries      | Rest of the project   | strict  | Maybe later |
| G14 | `addition_deletion_ratio`    | Lots of lines added with almost nothing removed                          | How it was made | Changed lines        | strict  | Working     |
| G15 | `rework_rate`                | Added lines that are never touched again in later commits                | How it was made | Project history      | strict  | Coming soon |
| G16 | `first_commit_dump`          | Most of the final code arriving in the very first commit                 | How it was made | Project history      | strict  | Maybe later |
| G17 | `temporal_velocity`          | Many commits made just seconds apart                                     | How it was made | Project history      | strict  | On hold     |
| G18 | `author_committer_skew`      | Odd gaps between when something was written and when it was committed, or timezone changes | How it was made | Project history | strict | On hold |
| G19 | `message_style_drift`        | Commit messages that read differently from the author's earlier ones     | How it was made | Author's past work   | strict  | On hold     |
| G20 | `stylometry_delta`           | Line length, quote style, and blank-line habits that differ from the author's earlier work | Style | Author's past work | strict | Coming soon |
| G21 | `vocabulary_delta`           | Few names in common with the author's earlier code                       | Names & words  | Author's past work    | strict  | Maybe later |

---

## Make it your own

MACnet uses the MIT license, so you don't have to keep any of these checks or the trained model. You can copy the project, remove checks you don't agree with, add your own, and train a new model on your own data. If you change the checks, set your own thresholds based on how often your version flags good code by mistake, instead of using the defaults.

To add a new check:

1. Write the check in `pkg/analyzer/signals/` and give it its own `SignalMeta`.
2. Register it in `FileChecks` or `DiffChecks` in `registry.go`.
3. For file checks only: add its name to `signalRegistry` in `pkg/ml/features.go`, then retrain the model.

If you skip a step, the registry tests will fail and tell you.
