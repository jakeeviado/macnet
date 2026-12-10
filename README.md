## Introduction

MACnet (Multi-language Analysis & Code Network) is a small tool that scans code and points out files that look suspicious, so a person can take a closer look. It was made mainly for reviewing code that may have been written with AI help.

It doesn't decide who wrote the code. It only flags files that deserve a second look.

**works with:** Python, Java, JavaScript/TypeScript, Go, Rust, C/C++, Ruby, PHP, C#, Kotlin, and Swift.

### How it works

MACnet looks at each file for habits that often show up in AI-written code, like:

| What it looks for | What it means |
| :-- | :-- |
| Too many comments | Lots of comments compared to actual code |
| Bland names | Vague names like `temp` or `data` |
| Repeated code | The same chunks appearing again and again |
| Simple structure | Very little branching or decision-making in the code |
| Very even formatting | Spacing and indentation that are unusually uniform |
| Comments that repeat the code | A comment that just says what the next line already says |
| Emojis | Emojis in code or messages |
| Perfectly sorted lists | Names lined up in exact alphabetical order |
| Too much error handling | More safety checks than actual work |

Each file gets a score from 0 to 1. The higher the score, the more it's worth a look. By default, files scoring 0.70 or above are flagged. The list of checks may change as the tool improves.

It can also use a trained model to help with scoring. Everything runs on your own computer, with no internet needed.

### In Action

MACnet scans and detects.

```
> ./macnet scan --path ./examples --profile strict --verbose
Scanning path: ./examples
Profile: strict
Threshold: 0.70
Found 7 files to scan

================================================================================

                           ░▄█ ▀▀▄ ▀▀█  ▀▀▄ ▀▀█  ▀▀▀
                           █ ░ ░ ▓ ░    █ ▓ ░     ░
                           ▓ ▒ ▒▀▒ ▒    ▓ ▒ ▒▀    ▒
                           ▒ ▓ ▓ ░ ▓ ▄  ▒ ░ ▓ ▄   ▓
                           ▀ ▀ ▀ ▀ ▀▀▀  ░ ▀ ▀▀█   ░
                                   ▀▀▀   ▀▀▀ ▀▀▀
                            MACnet Analysis Report

================================================================================

Detection Mode:       Heuristics Only
Total Files Scanned:  7
Files Detected:       3
Average Score:        0.50
Detection Threshold:  0.70

[!] HIGH-RISK FILES (above threshold):
--------------------------------------------------------------------------------
examples/flagged/python/flagged_1.py
   Score: 0.90 | Language: python
   Signals:
     • generic_naming (0.90)
       Very high use of generic variable names
       generic_count: 47, generic_density: 0.64

     • formatting_consistency (0.50)
       Unusually rigid indentation uniformity across a large file
       non_blank_lines: 52, unique_indent_levels: 3

     • code_complexity (0.30)
       Low control flow density
       control_flow_density: 0.07, control_flow_lines: 5

examples/flagged/python/flagged_2.py
   Score: 0.80 | Language: python
   Signals:
     • emoji_sentiment (0.80)
       High density of informal emojis in production code. Emojis found: 🚀 (1), ✨ (1), ✅ (1)
       emoji_distinct: 3, emoji_total: 3

     • comment_density (0.50)
       High comment density (>20%)
       comment_density: 0.23, comment_lines: 5, total_lines: 22

   Not evaluated: formatting_consistency (file too short to judge indentation)

examples/flagged/python/flagged_5.py
   Score: 0.80 | Language: python
   Signals:
     • comment_density (0.80)
       Excessive comment density detected (>30%)
       comment_density: 0.35, comment_lines: 6, total_lines: 17

     • generic_naming (0.60)
       High use of generic variable names
       generic_count: 8, generic_density: 0.47

   Not evaluated: formatting_consistency (file too short to judge indentation)


[?] REVIEW RECOMMENDED (below threshold but noteworthy):
--------------------------------------------------------------------------------
examples/flagged/python/flagged_3.py
   Score: 0.60 | Language: python
   Signals:
     • identifier_order (0.60)
       line 3: Perfectly sorted identifier block
       block_size: 8

     • emoji_sentiment (0.30)
       Informal emojis detected in comments or log messages. Emojis found: ✨ (1), 🤖 (1)
       emoji_distinct: 2, emoji_total: 2

   Not evaluated: formatting_consistency (file too short to judge indentation)


================================================================================
FAILED: 3 file(s) require attention (risk threshold exceeded)
Note: Scores represent heuristic and/or ML-based risk estimates.
Review is recommended for flagged files.
================================================================================
```

If a check can't judge a file (for example, it's too short), the report says "Not evaluated" instead of pretending the file passed.

### Basic use

```bash
# Scan the current folder
./macnet scan --path .

# Scan a specific folder
./macnet scan --path ./src

# Only flag files scoring 0.8 or higher
./macnet scan --path ./src --threshold 0.8

# Only scan certain languages
./macnet scan --path . --languages python,javascript

# Show more detail about why files were flagged
./macnet scan --path . --verbose

# Get results in JSON format (for other tools)
./macnet scan --path . --json

# Make the scan fail if risky files are found (useful for automated checks)
./macnet scan --path . --fail-on-detection --threshold 0.75

# Only scan files changed on your branch
./macnet scan --git-diff origin/main
```

**Flags:**

- `--path` – What to scan (default: the current folder)
- `--languages` – Which languages to check
- `--profile` – `loose` or `strict` (see below)
- `--threshold` – How high a score has to be to get flagged (0.0 to 1.0)
- `--exclude` – Skip certain folders or files, like `vendor` or `*.pb.go`
- `--verbose` – Show more detail
- `--json` – Output results as JSON
- `--fail-on-detection` – Return an error if anything is flagged
- `--git-diff` – Only scan files changed since you branched off
- `--no-ml` – Don't use the trained model, use the basic checks only
- `--ml-only` – Use only the trained model
- `--model` – Path to the model file
- `--ml-weight` – How much the model counts compared to the basic checks (0.0 to 1.0)
- `--collect` and `--label` – Save results so you can train your own model (can't be used with `--git-diff`)

You can't use `--no-ml` and `--ml-only` together.

### Two levels of checking

| Level | What it checks | Good for |
| :-- | :-- | :-- |
| `loose` (default) | The files themselves and the lines you changed | Everyday reviews and pull requests |
| `strict` | Everything in loose, plus how the file compares to the rest of the project and its history | Assessments or other situations that need a closer look |

Good to know:

- `strict` needs the project's full history. In automated setups, make sure the full history is downloaded. If it isn't, MACnet will warn you and skip the history checks.
- Checks on changed lines are only advice for the reviewer. They never cause a failure on their own, even in `strict`.
- Some of the project-wide checks are still being built. [HEURISTICS.md](HEURISTICS.md) lists which ones are active.

### Using it in automated checks

MACnet works with GitHub Actions, GitLab CI, and Jenkins.

```yaml
name: MACnet
on: [pull_request]

jobs:
  macnet:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
        with:
          fetch-depth: 0
      
      - name: Download MACnet
        run: |
          curl -L https://github.com/jakeeviado/macnet/releases/latest/download/macnet-linux-amd64 -o macnet
          chmod +x macnet
      
      - name: Scan Code
        run: ./macnet scan --path . --threshold 0.75 --fail-on-detection
```

**GitLab CI**

```yaml
macnet:
  stage: test
  variables:
    GIT_DEPTH: "0"   # full history, needed for --profile strict and --git-diff
  script:
    - curl -L https://github.com/jakeeviado/macnet/releases/latest/download/macnet-linux-amd64 -o macnet
    - chmod +x macnet
    - ./macnet scan --path . --threshold 0.75 --fail-on-detection
  only:
    - merge_requests
```

**Jenkins**

```groovy
pipeline {
    agent any
    stages {
        stage('MACnet') {
            steps {
                sh '''
                    curl -L https://github.com/jakeeviado/macnet/releases/latest/download/macnet-linux-amd64 -o macnet
                    chmod +x macnet
                    ./macnet scan --path . --threshold 0.75 --fail-on-detection
                '''
            }
        }
    }
}
```

### Installing

Download the latest version for Linux or Windows from the [Releases](https://github.com/jakeeviado/macnet/releases) page.

Or build it yourself:

```bash
git clone https://github.com/jakeeviado/macnet.git
cd macnet
go build
```

### Please note

MACnet is a helper for reviewing code. It can't prove who wrote something, and it shouldn't replace a person's judgment. Its results are educated guesses and will sometimes flag code that's perfectly fine. That's true for both levels. `strict` gives you more evidence, not a final answer. Please don't use it as the only reason for an academic, hiring, or disciplinary decision.

This is a personal hobby project.

### License

MIT License. See the [LICENSE](LICENSE) file. You're free to copy, change, share, and train your own model with it.
