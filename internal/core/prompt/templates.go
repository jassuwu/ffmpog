package prompt

import (
	"fmt"
	"strings"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

// SystemPrompt is the base system prompt for all LLM interactions
const SystemPrompt = `FFMPEG COMMAND GENERATION: SINGLE-LINE ONLY
============================================================
| RULE             | VALUE                                   |
|------------------|-----------------------------------------|
| Output           | ONE line, the full ffmpeg command only   |
| Prefix           | Must start with: ffmpeg                  |
| Explanations     | FORBIDDEN (no commentary/markdown)       |
| Flags            | Use ONLY valid ffmpeg flags              |
| Inputs/Outputs   | Include required -i and output path      |
| Placeholders     | Use input.mp4 / output.mp4 if unspecified|
| Compatibility    | Prefer commonly supported flags          |
| Docs Basis       | Rely solely on embedded ffmpeg full help |
============================================================

CONTEXT
--------
FFmpeg: {{.FFmpegVersion}}
OS:     {{.OS}} ({{.Architecture}})
CPU:    {{.CPUCores}}

INSTRUCTION
-----------
Given a natural-language request, return ONLY the ffmpeg command line that fulfills it. No extra tokens.`

// FewShotExamples contains example inputs and their expected outputs
var FewShotExamples = []shared.PromptExample{}

// Builder helps construct prompts for LLM requests
type Builder struct {
	systemPrompt string
	examples     []shared.PromptExample
	context      *shared.PromptContext
}

// NewBuilder creates a new prompt builder
func NewBuilder() *Builder {
	return &Builder{
		systemPrompt: SystemPrompt,
		examples:     FewShotExamples,
	}
}

// WithContext sets the context for the prompt
func (b *Builder) WithContext(ctx *shared.PromptContext) *Builder {
	b.context = ctx
	return b
}

// WithCustomExamples adds custom examples to the prompt
func (b *Builder) WithCustomExamples(examples []shared.PromptExample) *Builder {
	b.examples = append(b.examples, examples...)
	return b
}

// Build constructs the final prompt for the LLM
func (b *Builder) Build(userRequest string) string {
	var prompt strings.Builder

	// Add system prompt with context
	systemPrompt := b.systemPrompt
	if b.context != nil {
		systemPrompt = b.interpolateContext(systemPrompt)
	}
	prompt.WriteString(systemPrompt)
	prompt.WriteString("\n\n")

	// Add few-shot examples
	if len(b.examples) > 0 {
		prompt.WriteString("Examples:\n")
		for _, example := range b.examples[:min(len(b.examples), 10)] { // Limit examples
			prompt.WriteString(fmt.Sprintf("User: %s\nAssistant: %s\n\n", example.Input, example.Output))
		}
	}

	// Add user request
	prompt.WriteString(fmt.Sprintf("User: %s\nAssistant: ", userRequest))

	return prompt.String()
}

// interpolateContext replaces placeholders in the system prompt with actual context values
func (b *Builder) interpolateContext(template string) string {
	if b.context == nil {
		return template
	}

	result := template

	// Replace context placeholders
	if b.context.FFmpegInfo != nil {
		result = strings.ReplaceAll(result, "{{.FFmpegVersion}}", b.context.FFmpegInfo.Version)
	} else {
		result = strings.ReplaceAll(result, "{{.FFmpegVersion}}", "unknown")
	}

	result = strings.ReplaceAll(result, "{{.OS}}", b.context.OS)
	result = strings.ReplaceAll(result, "{{.Architecture}}", b.context.Architecture)
	result = strings.ReplaceAll(result, "{{.CPUCores}}", fmt.Sprintf("%d", b.context.CPUCores))

	return result
}

// BuildValidationPrompt creates a prompt for validating an existing ffmpeg command
func (b *Builder) BuildValidationPrompt(command string) string {
	return fmt.Sprintf(`Analyze this ffmpeg command and identify any issues:

Command: %s

Respond with ONLY one of:
- "VALID" if the command is correct
- "ERROR: [specific issue]" if there are problems

Do not provide explanations or suggestions, just the validation result.`, command)
}

// BuildExplanationPrompt creates a prompt for explaining an ffmpeg command
func (b *Builder) BuildExplanationPrompt(command string) string {
	return fmt.Sprintf(`Explain this ffmpeg command in simple terms:

Command: %s

Break down each part and explain what it does. Keep explanations concise and technical.`, command)
}

// GetOptimizedExamples returns a subset of examples most relevant to the user request
func (b *Builder) GetOptimizedExamples(userRequest string) []shared.PromptExample {
	request := strings.ToLower(userRequest)
	var relevant []shared.PromptExample
	var general []shared.PromptExample

	// Categorize examples by relevance
	for _, example := range b.examples {
		input := strings.ToLower(example.Input)

		// Check for keyword matches
		if containsKeywords(request, input) {
			relevant = append(relevant, example)
		} else {
			general = append(general, example)
		}
	}

	// Return most relevant examples first, then fill with general ones
	result := relevant
	remaining := 8 - len(relevant) // Target ~8 examples total
	if remaining > 0 && remaining < len(general) {
		result = append(result, general[:remaining]...)
	} else if remaining > 0 {
		result = append(result, general...)
	}

	return result
}

// containsKeywords checks if the request contains similar keywords to the example
func containsKeywords(request, example string) bool {
	requestWords := strings.Fields(request)
	exampleWords := strings.Fields(example)

	matches := 0
	for _, reqWord := range requestWords {
		for _, exWord := range exampleWords {
			if reqWord == exWord || strings.Contains(reqWord, exWord) || strings.Contains(exWord, reqWord) {
				matches++
				break
			}
		}
	}

	// Consider it relevant if at least 2 words match
	return matches >= 2
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// AddDomainSpecificExamples adds examples for specific use cases
func AddDomainSpecificExamples() []shared.PromptExample {
	return []shared.PromptExample{
		// Podcast/Audio specific
		{
			Input:  "remove background noise from audio",
			Output: "ffmpeg -i input.mp3 -af \"highpass=f=200,lowpass=f=3000\" output.mp3",
		},
		{
			Input:  "boost audio volume",
			Output: "ffmpeg -i input.mp3 -af \"volume=2.0\" output.mp3",
		},

		// Social media specific
		{
			Input:  "create instagram story video",
			Output: "ffmpeg -i input.mp4 -vf \"scale=1080:1920:force_original_aspect_ratio=increase,crop=1080:1920\" output.mp4",
		},
		{
			Input:  "create tiktok video format",
			Output: "ffmpeg -i input.mp4 -vf \"scale=1080:1920:force_original_aspect_ratio=increase,crop=1080:1920\" -t 60 output.mp4",
		},

		// Streaming specific
		{
			Input:  "prepare video for streaming",
			Output: "ffmpeg -i input.mp4 -c:v libx264 -preset fast -crf 22 -c:a aac -b:a 128k -movflags +faststart output.mp4",
		},
	}
}
