package shared

import (
	"context"
	"time"
)

// Config represents the application configuration
type Config struct {
	// Single-provider (Gemini) configuration
	APIKey      string            `json:"api_key"`
	Temperature float32           `json:"temperature"`
	Custom      map[string]string `json:"custom,omitempty"`
}

// UI removed – CLI-only build

// LLMProvider defines the interface for language model providers
type LLMProvider interface {
	// Generate takes a prompt and returns the generated text
	Generate(ctx context.Context, prompt string) (*LLMResponse, error)
	// Name returns the provider name
	Name() string
	// IsAvailable checks if the provider is configured and ready
	IsAvailable() bool
}

// LLMResponse represents the response from an LLM provider
type LLMResponse struct {
	Text     string        `json:"text"`
	Latency  time.Duration `json:"latency"`
	Provider string        `json:"provider"`
	Model    string        `json:"model"`
	Usage    *TokenUsage   `json:"usage,omitempty"`
}

// TokenUsage represents token consumption metrics
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// FFmpegCommand represents a parsed ffmpeg command
type FFmpegCommand struct {
	Raw         string            `json:"raw"`
	Binary      string            `json:"binary"`
	GlobalFlags []Flag            `json:"global_flags"`
	Inputs      []InputSpec       `json:"inputs"`
	Outputs     []OutputSpec      `json:"outputs"`
	Filters     []FilterSpec      `json:"filters"`
	Valid       bool              `json:"valid"`
	Errors      []string          `json:"errors,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Flag represents a command-line flag
type Flag struct {
	Name        string   `json:"name"`
	Value       string   `json:"value,omitempty"`
	Values      []string `json:"values,omitempty"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
}

// InputSpec represents an input file specification
type InputSpec struct {
	Path    string `json:"path"`
	Format  string `json:"format,omitempty"`
	Options []Flag `json:"options,omitempty"`
}

// OutputSpec represents an output file specification
type OutputSpec struct {
	Path    string `json:"path"`
	Format  string `json:"format,omitempty"`
	Codec   string `json:"codec,omitempty"`
	Options []Flag `json:"options,omitempty"`
}

// FilterSpec represents a filter specification
type FilterSpec struct {
	Name        string            `json:"name"`
	Parameters  map[string]string `json:"parameters,omitempty"`
	Description string            `json:"description,omitempty"`
}

// FFmpegInfo represents information about the ffmpeg binary
type FFmpegInfo struct {
	Path          string   `json:"path"`
	Version       string   `json:"version"`
	BuildDate     string   `json:"build_date,omitempty"`
	Configuration string   `json:"configuration,omitempty"`
	Codecs        []string `json:"codecs,omitempty"`
	Formats       []string `json:"formats,omitempty"`
}

// ExecutionResult represents the result of executing an ffmpeg command
type ExecutionResult struct {
	Command   string        `json:"command"`
	ExitCode  int           `json:"exit_code"`
	Stdout    string        `json:"stdout"`
	Stderr    string        `json:"stderr"`
	Duration  time.Duration `json:"duration"`
	Success   bool          `json:"success"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
}

// PromptContext represents context information for LLM prompts
type PromptContext struct {
	FFmpegInfo   *FFmpegInfo       `json:"ffmpeg_info"`
	OS           string            `json:"os"`
	Architecture string            `json:"architecture"`
	CPUCores     int               `json:"cpu_cores"`
	UserRequest  string            `json:"user_request"`
	Examples     []PromptExample   `json:"examples,omitempty"`
	Constraints  map[string]string `json:"constraints,omitempty"`
}

// PromptExample represents a few-shot example for the LLM
type PromptExample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// ValidationError represents a command validation error
type ValidationError struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	Position   int    `json:"position,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

// Explanation represents an explanation of a command component
type Explanation struct {
	Component     string `json:"component"`
	Description   string `json:"description"`
	Example       string `json:"example,omitempty"`
	Documentation string `json:"documentation,omitempty"`
	Category      string `json:"category"`
}

// TelemetryEvent represents an analytics event
type TelemetryEvent struct {
	Type       string         `json:"type"`
	Timestamp  time.Time      `json:"timestamp"`
	Properties map[string]any `json:"properties"`
	UserID     string         `json:"user_id,omitempty"`
}

// Constants for providers, themes, and other enums
const (
	// Provider constant (Gemini)
	ProviderGemini = "gemini"

	// Default Gemini model
	ModelGeminiFlash = "gemini-2.0-flash"

	// Validation error types
	ValidationErrorSyntax   = "syntax"
	ValidationErrorSecurity = "security"
	ValidationErrorFFmpeg   = "ffmpeg"
	ValidationErrorMissing  = "missing"

	// Explanation categories
	ExplanationCategoryInput  = "input"
	ExplanationCategoryOutput = "output"
	ExplanationCategoryFilter = "filter"
	ExplanationCategoryGlobal = "global"
	ExplanationCategoryCodec  = "codec"
	ExplanationCategoryFormat = "format"

	// Telemetry event types
	TelemetryEventGenerate = "generate"
	TelemetryEventExecute  = "execute"
	TelemetryEventValidate = "validate"
	TelemetryEventError    = "error"
)

// Default configuration values
var (
	DefaultConfig = Config{
		Temperature: 0.1,
	}
)
