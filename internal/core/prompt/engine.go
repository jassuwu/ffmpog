package prompt

import (
	"context"
	"runtime"
	"strings"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

// Engine handles prompt generation and LLM interaction
type Engine struct {
	llmManager LLMManager
	builder    *Builder
}

// LLMManager interface to avoid circular dependencies
type LLMManager interface {
	Generate(ctx context.Context, prompt string) (*shared.LLMResponse, error)
	GetProviderInfo() (string, string, error)
}

// NewEngine creates a new prompt engine
func NewEngine(llmManager LLMManager) *Engine {
	return &Engine{
		llmManager: llmManager,
		builder:    NewBuilder(),
	}
}

// GenerateCommand generates an ffmpeg command from a natural language request
func (e *Engine) GenerateCommand(ctx context.Context, request string, ffmpegInfo *shared.FFmpegInfo) (*shared.FFmpegCommand, error) {
	// Prepare context
	os, arch := shared.GetOSInfo()
	promptContext := &shared.PromptContext{
		FFmpegInfo:   ffmpegInfo,
		OS:           os,
		Architecture: arch,
		CPUCores:     runtime.NumCPU(),
		UserRequest:  request,
	}

	// Build optimized prompt
	builder := e.builder.WithContext(promptContext)

	// Get relevant examples for this request
	relevantExamples := builder.GetOptimizedExamples(request)
	builder = builder.WithCustomExamples(relevantExamples[:0]) // Clear and add relevant ones
	for _, example := range relevantExamples {
		builder.examples = append(builder.examples[:0], example) // Replace with relevant
		break                                                    // For now, just replace with the most relevant
	}

	prompt := builder.Build(request)

	// Generate response
	response, err := e.llmManager.Generate(ctx, prompt)
	if err != nil {
		return nil, shared.WrapError(err, "failed to generate command")
	}

	// Parse and validate the response
	command := strings.TrimSpace(response.Text)

	// Clean up the response (remove any markdown, explanations, etc.)
	command = e.cleanResponse(command)

	// Create FFmpegCommand struct
	ffmpegCmd := &shared.FFmpegCommand{
		Raw:   command,
		Valid: shared.IsValidFFmpegCommand(command),
	}

	if !ffmpegCmd.Valid {
		ffmpegCmd.Errors = []string{"Generated command failed basic validation"}
	}

	// Add metadata
	ffmpegCmd.Metadata = map[string]string{
		"provider":     response.Provider,
		"model":        response.Model,
		"latency_ms":   string(rune(response.Latency.Milliseconds())),
		"user_request": request,
	}

	return ffmpegCmd, nil
}

// ValidateCommand validates an existing ffmpeg command
func (e *Engine) ValidateCommand(ctx context.Context, command string) (*shared.ValidationErrors, error) {
	prompt := e.builder.BuildValidationPrompt(command)

	response, err := e.llmManager.Generate(ctx, prompt)
	if err != nil {
		return nil, shared.WrapError(err, "failed to validate command")
	}

	result := strings.TrimSpace(response.Text)

	var errors shared.ValidationErrors

	if strings.HasPrefix(strings.ToUpper(result), "ERROR:") {
		error := shared.ValidationError{
			Type:    shared.ValidationErrorSyntax,
			Message: strings.TrimPrefix(result, "ERROR:"),
		}
		errors = append(errors, error)
	} else if !strings.HasPrefix(strings.ToUpper(result), "VALID") {
		// Unexpected response format
		error := shared.ValidationError{
			Type:    shared.ValidationErrorSyntax,
			Message: "Unexpected validation response: " + result,
		}
		errors = append(errors, error)
	}

	return &errors, nil
}

// ExplainCommand generates an explanation for an ffmpeg command
func (e *Engine) ExplainCommand(ctx context.Context, command string) ([]shared.Explanation, error) {
	prompt := e.builder.BuildExplanationPrompt(command)

	response, err := e.llmManager.Generate(ctx, prompt)
	if err != nil {
		return nil, shared.WrapError(err, "failed to explain command")
	}

	// Parse the explanation response into structured explanations
	explanations := e.parseExplanation(response.Text, command)

	return explanations, nil
}

// cleanResponse cleans up the LLM response to extract just the command
func (e *Engine) cleanResponse(response string) string {
	lines := strings.Split(response, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip markdown code blocks
		if strings.HasPrefix(line, "```") {
			continue
		}

		// Skip explanatory text
		if strings.Contains(line, "This command") ||
			strings.Contains(line, "Here's") ||
			strings.Contains(line, "The command") {
			continue
		}

		// Look for lines starting with ffmpeg
		if strings.HasPrefix(line, "ffmpeg ") {
			return line
		}
	}

	// If no ffmpeg command found, return the first non-empty line
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "```") {
			return line
		}
	}

	return response
}

// parseExplanation parses the explanation text into structured explanations
func (e *Engine) parseExplanation(explanationText, command string) []shared.Explanation {
	var explanations []shared.Explanation

	// Split command into parts for analysis
	parts := strings.Fields(command)

	// Create a basic explanation structure
	// This is a simplified version - a more sophisticated implementation
	// would parse the LLM response more intelligently

	explanations = append(explanations, shared.Explanation{
		Component:   "command",
		Description: explanationText,
		Category:    shared.ExplanationCategoryGlobal,
	})

	// Add component-specific explanations based on detected flags
	for i, part := range parts {
		if strings.HasPrefix(part, "-") {
			category := e.categorizeFlag(part)

			var value string
			if i+1 < len(parts) && !strings.HasPrefix(parts[i+1], "-") {
				value = parts[i+1]
			}

			explanations = append(explanations, shared.Explanation{
				Component:   part,
				Description: e.getFlagDescription(part, value),
				Category:    category,
			})
		}
	}

	return explanations
}

// categorizeFlag categorizes an ffmpeg flag
func (e *Engine) categorizeFlag(flag string) string {
	switch {
	case flag == "-i":
		return shared.ExplanationCategoryInput
	case strings.HasPrefix(flag, "-c:v") || flag == "-vcodec":
		return shared.ExplanationCategoryCodec
	case strings.HasPrefix(flag, "-c:a") || flag == "-acodec":
		return shared.ExplanationCategoryCodec
	case flag == "-vf" || flag == "-af":
		return shared.ExplanationCategoryFilter
	case flag == "-f":
		return shared.ExplanationCategoryFormat
	default:
		return shared.ExplanationCategoryGlobal
	}
}

// getFlagDescription provides a basic description for common flags
func (e *Engine) getFlagDescription(flag, value string) string {
	descriptions := map[string]string{
		"-i":       "Input file: " + value,
		"-c:v":     "Video codec: " + value,
		"-c:a":     "Audio codec: " + value,
		"-vf":      "Video filter: " + value,
		"-af":      "Audio filter: " + value,
		"-f":       "Output format: " + value,
		"-crf":     "Constant Rate Factor (quality): " + value,
		"-b:v":     "Video bitrate: " + value,
		"-b:a":     "Audio bitrate: " + value,
		"-ss":      "Start time: " + value,
		"-t":       "Duration: " + value,
		"-vframes": "Number of video frames: " + value,
		"-an":      "Disable audio",
		"-vn":      "Disable video",
	}

	if desc, exists := descriptions[flag]; exists {
		return desc
	}

	return "Flag: " + flag + " " + value
}

// GetSuggestions provides command suggestions based on partial input
func (e *Engine) GetSuggestions(partialRequest string) []string {
	suggestions := []string{}

	// Simple keyword-based suggestions
	keywords := map[string][]string{
		"convert":  {"convert video to gif", "convert audio to mp3", "convert to webm"},
		"resize":   {"resize video to 1080p", "resize to 720p", "resize maintaining aspect ratio"},
		"compress": {"compress video for web", "compress audio", "reduce file size"},
		"extract":  {"extract audio from video", "extract frames", "extract subtitle"},
		"trim":     {"trim video from start", "trim to 30 seconds", "cut video segment"},
		"merge":    {"merge videos", "merge audio files", "concatenate videos"},
		"rotate":   {"rotate video 90 degrees", "rotate 180 degrees", "flip horizontally"},
		"speed":    {"speed up video 2x", "slow down video", "change playback speed"},
	}

	partialLower := strings.ToLower(partialRequest)

	for keyword, examples := range keywords {
		if strings.Contains(partialLower, keyword) {
			suggestions = append(suggestions, examples...)
		}
	}

	// If no keyword matches, provide general suggestions
	if len(suggestions) == 0 {
		suggestions = []string{
			"convert video to gif",
			"resize video to 1080p",
			"compress video for web",
			"extract audio from video",
			"trim video to 30 seconds",
		}
	}

	return suggestions
}
