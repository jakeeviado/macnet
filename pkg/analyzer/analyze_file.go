// Package analyzer runs the heuristic checks and returns their signals.
//
// # ADDING A SIGNAL
//
//  1. Write the check under analyzer/signals with its own SignalMeta. It
//     returns signal.NewSignal(meta, score, evidence...) when it ran, or
//     signal.Skipped(meta, reason) when it could not evaluate the input.
//
//  2. Add it to signals.FileChecks in analyzer/signals/registry.go.
//
//  3. Append its name to signalRegistry in pkg/ml/features.go. NumFeatures
//     follows automatically, but the vector length changes, so the ONNX model
//     must be retrained.
//
// The tests in this package fail if a file check is missing from the ML
// registry or if a check reports the wrong metadata.
package analyzer

import (
	"macnet/pkg/analyzer/signals"
	"macnet/pkg/signal"
)

type Analyzer struct{}

// New returns an Analyzer.
func New() *Analyzer {
	return &Analyzer{}
}

// AnalyzeFile runs every check against the provided code and returns one
// signal per check.
func (a *Analyzer) AnalyzeFile(code string, language string) []signal.Signal {
	sigList := make([]signal.Signal, 0, len(signals.FileChecks))
	for _, c := range signals.FileChecks {
		sigList = append(sigList, c.Run(code))
	}
	return sigList
}
