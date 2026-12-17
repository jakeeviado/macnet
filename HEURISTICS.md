## MACnet Heuristic Signals

## How to read this

Every check looks at the contents of one file. **Type** is what kind of thing it measures:

- **Names & words:** the names and vocabulary used in the code.
- **Style:** formatting and comments.
- **Code shape:** how the code is built.

---

## File checks

All of these feed the trained model.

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

## Make it your own

MACnet uses the MIT license, so you don't have to keep any of these checks or the trained model. You can copy the project, remove checks you don't agree with, add your own, and train a new model on your own data. If you change the checks, set your own thresholds based on how often your version flags good code by mistake, instead of using the defaults.

To add a new check:

1. Write the check in `pkg/analyzer/signals/` and give it its own `SignalMeta`.
2. Register it in `FileChecks` in `registry.go`.
3. Add its name to `signalRegistry` in `pkg/ml/features.go`, then retrain the model.

If you skip a step, the registry tests will fail and tell you.
