package cmd

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"macnet/pkg/detector"
	"macnet/pkg/reporter"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	scanPath     string
	languages    []string
	threshold    float64
	failOnDetect bool
	excludePaths []string
	gitDiff      string
	trainingData bool
	label        string
	modelPath    string
	noML         bool
	mlOnly       bool
	mlWeight     float64
)

var supportedExts = map[string]bool{
	".py":    true, // Python
	".java":  true, // Java
	".js":    true, // JavaScript
	".ts":    true, // TypeScript
	".go":    true, // Go
	".rs":    true, // Rust
	".cpp":   true, // C++
	".c":     true, // C
	".h":     true, // C/C++ headers
	".rb":    true, // Ruby
	".php":   true, // PHP
	".cs":    true, // C#
	".kt":    true, // Kotlin
	".swift": true, // Swift
}

var skippedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"target": true, "build": true, "dist": true,
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan code for elevated-risk patterns",
	Long: `Scan source code files for patterns that may indicate elevated risk in AI-assisted workflows.

Examples:
  # Scan current directory
  macnet scan --path .

  # Scan with specific languages
  macnet scan --path ./src --languages python,java,javascript

  # Scan the changes on this branch against main
  macnet scan --git-diff origin/main --threshold 0.75

  # Fail CI build if high-risk patterns detected
  macnet scan --path . --fail-on-detection --threshold 0.8`,
	RunE: runScan,
}

func init() {
	rootCmd.AddCommand(scanCmd)

	scanCmd.Flags().StringVarP(&scanPath, "path", "p", ".", "path to scan")
	scanCmd.Flags().StringSliceVarP(&languages, "languages", "l", []string{}, "languages to scan (e.g., python,java,go)")
	scanCmd.Flags().Float64VarP(&threshold, "threshold", "t", 0.7, "detection threshold (0.0-1.0)")
	scanCmd.Flags().BoolVar(&failOnDetect, "fail-on-detection", false, "exit with error code if high-risk patterns are detected")
	scanCmd.Flags().StringSliceVar(&excludePaths, "exclude", []string{}, "paths or patterns to exclude from scanning (e.g., vendor, *.pb.go, src/gen)")
	scanCmd.Flags().StringVar(&gitDiff, "git-diff", "", "scan only files changed since the merge-base with the given branch")
	scanCmd.Flags().BoolVar(&trainingData, "collect", false, "save scan results to local training CSV")
	scanCmd.Flags().StringVar(&label, "label", "", "label for training data: 'flagged' or 'human'")
	scanCmd.Flags().StringVar(&modelPath, "model", "", "path to ONNX model file")
	scanCmd.Flags().BoolVar(&noML, "no-ml", false, "disable ML inference (heuristics only)")
	scanCmd.Flags().BoolVar(&mlOnly, "ml-only", false, "use ML only (fail if model not available)")
	scanCmd.Flags().Float64Var(&mlWeight, "ml-weight", 0.7, "weight given to ML score (0.0-1.0)")
	scanCmd.MarkFlagsMutuallyExclusive("no-ml", "ml-only")
}

// validateFlags fails fast, before any scanning work happens.
func validateFlags() error {
	if threshold < 0 || threshold > 1 {
		return fmt.Errorf("--threshold must be between 0.0 and 1.0, got %.2f", threshold)
	}
	if mlWeight < 0 || mlWeight > 1 {
		return fmt.Errorf("--ml-weight must be between 0.0 and 1.0, got %.2f", mlWeight)
	}
	if mlOnly && modelPath == "" {
		return fmt.Errorf("--ml-only requires --model")
	}
	if trainingData {
		if label != "flagged" && label != "human" {
			return fmt.Errorf("please specify --label as 'flagged' or 'human' when using --collect")
		}
		if gitDiff != "" {
			return fmt.Errorf("--collect is not supported together with --git-diff (training data is file-level)")
		}
	}
	return nil
}

func runScan(cmd *cobra.Command, args []string) error {
	verbose := viper.GetBool("verbose")
	jsonOutput := viper.GetBool("json")

	if err := validateFlags(); err != nil {
		return err
	}
	// Flags are valid from here on, so runtime failures (including
	// --fail-on-detection) should not dump the usage text.
	cmd.SilenceUsage = true

	if verbose {
		fmt.Fprintf(os.Stderr, "Scanning path: %s\n", scanPath)
		fmt.Fprintf(os.Stderr, "Threshold: %.2f\n", threshold)
		if len(languages) > 0 {
			fmt.Fprintf(os.Stderr, "Languages: %v\n", languages)
		}
	}

	det, err := detector.New(detector.DetectorConfiguration{
		Threshold:    threshold,
		Languages:    languages,
		ExcludePaths: excludePaths,
		IsVerbose:    verbose,
		ModelPath:    modelPath,
		UseML:        !noML && modelPath != "",
		MLWeight:     mlWeight,
		IsMLOnly:     mlOnly,
	})
	if err != nil {
		return err
	}

	var results *detector.ScanResults

	if gitDiff != "" {
		if verbose {
			fmt.Fprintf(os.Stderr, "Analyzing git diff against: %s\n", gitDiff)
		}
		paths, err := changedFiles(gitDiff, excludePaths)
		if err != nil {
			return fmt.Errorf("failed to list changed files: %w", err)
		}

		if len(paths) == 0 {
			fmt.Fprintln(os.Stderr, "No supported files changed; nothing to scan")
			results = &detector.ScanResults{}
		} else {
			if verbose {
				fmt.Fprintf(os.Stderr, "Found %d changed files to scan\n", len(paths))
			}

			results, err = det.ScanFiles(paths)
			if err != nil {
				return fmt.Errorf("scan failed: %w", err)
			}
		}
	} else {
		files, err := collectFiles(scanPath, excludePaths)
		if err != nil {
			return fmt.Errorf("failed to collect files: %w", err)
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "Found %d files to scan\n", len(files))
		}

		results, err = det.ScanFiles(files)
		if err != nil {
			return fmt.Errorf("scan failed: %w", err)
		}

		if trainingData {
			isFlagged := label == "flagged"
			if err := det.LogTrainingData(results, isFlagged); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to log training data: %v\n", err)
			} else {
				// stderr, so --json output on stdout stays valid
				fmt.Fprintln(os.Stderr, "Successfully logged results to macnet_training.csv")
			}
		}
	}

	hasDetections := results.HasDetections(threshold)

	rep := reporter.New(reporter.Config{
		JSONOutput: jsonOutput,
		Verbose:    verbose,
		Threshold:  threshold,
	})

	if err := rep.Report(results); err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	if failOnDetect && hasDetections {
		return fmt.Errorf("high-risk code detected above threshold %.2f", threshold)
	}

	return nil
}

// ---------------------------------------------------------------------------
// File collection
// ---------------------------------------------------------------------------

func collectFiles(root string, exclude []string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err // unreadable or missing root is fatal
			}
			fmt.Fprintf(os.Stderr, "Warning: skipping %s: %v\n", p, err)
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if p != root && isExcluded(p, exclude) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if p != root && skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		if isSupportedFile(p) {
			files = append(files, p)
		}
		return nil
	})

	return files, err
}

// isExcluded reports whether name matches any --exclude entry. An entry
// matches if it is the path itself, a parent directory of it, a glob that
// matches the whole path, or (when it has no slash) a glob that matches any
// single path segment, so `--exclude node_modules` works at any depth.
func isExcluded(name string, patterns []string) bool {
	p := filepath.ToSlash(filepath.Clean(name))
	segments := strings.Split(p, "/")

	for _, pat := range patterns {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		pat = filepath.ToSlash(filepath.Clean(pat))
		if pat == "." {
			continue
		}

		if p == pat || strings.HasPrefix(p, pat+"/") {
			return true
		}
		if ok, _ := path.Match(pat, p); ok {
			return true
		}
		if !strings.Contains(pat, "/") {
			for _, seg := range segments {
				if ok, _ := path.Match(pat, seg); ok {
					return true
				}
			}
		}
	}
	return false
}

func isSupportedFile(p string) bool {
	return supportedExts[strings.ToLower(filepath.Ext(p))]
}

// ---------------------------------------------------------------------------
// Git
// ---------------------------------------------------------------------------

// git runs a git command and returns trimmed stdout. On failure the error
// includes git's own stderr message.
func git(args ...string) (string, error) {
	c := exec.Command("git", args...)
	var stderr bytes.Buffer
	c.Stderr = &stderr

	out, err := c.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// changedFiles returns the supported source files that differ between HEAD and
// its merge-base with base (the three-dot form), so changes that landed on base
// after this branch forked are ignored. Files that were only renamed or moved
// are left out. Paths are relative to the current directory, and only files
// under it are included. Uncommitted changes are not included.
func changedFiles(base string, exclude []string) ([]string, error) {
	out, err := git(
		"diff", "--name-only", "-z", "-M100%",
		"--diff-filter=ACM", "--relative",
		base+"...HEAD",
	)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, name := range strings.Split(out, "\x00") {
		if !isSupportedFile(name) || isExcluded(name, exclude) {
			continue
		}
		// Empty files (e.g. __init__.py) have nothing to score.
		if info, err := os.Stat(name); err == nil && info.Size() == 0 {
			continue
		}
		files = append(files, name)
	}
	return files, nil
}
