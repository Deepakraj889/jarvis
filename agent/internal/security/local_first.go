package security

import (
	"strings"
)

type ContextCompiler struct {
	filter *Filter
}

func NewContextCompiler() *ContextCompiler {
	return &ContextCompiler{
		filter: NewFilter(),
	}
}

func (cc *ContextCompiler) Compile(rawContext string) string {
	result := cc.filter.Process(rawContext)
	return result.Text
}

func (cc *ContextCompiler) CompileForCloud(rawContext string) string {
	cleaned := cc.filter.StripMetadata(rawContext)
	result := cc.filter.Process(cleaned)
	return result.Text
}

func (cc *ContextCompiler) ExtractSummary(rawText string, maxLen int) string {
	if len(rawText) <= maxLen {
		return rawText
	}

	trimmed := rawText[:maxLen]
	lastSpace := strings.LastIndex(trimmed, " ")
	if lastSpace > 0 {
		trimmed = trimmed[:lastSpace]
	}

	return trimmed + "..."
}

func (cc *ContextCompiler) IsSafeForCloud(text string) bool {
	result := cc.filter.Process(text)
	return result.Action == ActionPass
}
