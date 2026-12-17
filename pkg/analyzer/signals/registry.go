package signals

import "macnet/pkg/signal"

// FileCheck pairs a check with its metadata.
type FileCheck struct {
	Meta signal.SignalMeta
	Run  func(code string) signal.Signal
}

// FileChecks lists every file-scope check. Register new file checks here,
// and also append their name to signalRegistry in pkg/ml/features.go.
var FileChecks = []FileCheck{
	{commentDensityMeta, CheckCommentDensity},
	{genericNamingMeta, CheckGenericNaming},
	{repetitivePatternsMeta, CheckRepetitivePatterns},
	{codeComplexityMeta, CheckCodeComplexity},
	{formattingConsistencyMeta, CheckFormattingConsistency},
	{commentRedundancyMeta, CheckCommentRedundancy},
	{emojiSentimentMeta, CheckEmojiSentiment},
	{identifierOrderMeta, CheckIdentifierOrder},
	{defensiveRatioMeta, CheckDefensiveRatio},
}
