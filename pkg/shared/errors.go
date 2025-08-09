package shared

import (
	"errors"
	"fmt"
)

// Sentinel errors for common error conditions
var (
	ErrFFmpegNotFound      = errors.New("ffmpeg binary not found in PATH")
	ErrInvalidCommand      = errors.New("invalid ffmpeg command")
	ErrUnsafeCommand       = errors.New("command contains unsafe operations")
	ErrProviderNotFound    = errors.New("LLM provider not found or not configured")
	ErrProviderUnavailable = errors.New("LLM provider is unavailable")
	ErrConfigNotFound      = errors.New("configuration file not found")
	ErrInvalidConfig       = errors.New("invalid configuration")
	ErrNetworkError        = errors.New("network error")
	ErrRateLimited         = errors.New("rate limited by provider")
	ErrInvalidAPIKey       = errors.New("invalid API key")
	ErrInsufficientQuota   = errors.New("insufficient quota")
)

// FFmpegError represents an error from ffmpeg execution
type FFmpegError struct {
	Command  string
	ExitCode int
	Stderr   string
	Stdout   string
}

func (e *FFmpegError) Error() string {
	return fmt.Sprintf("ffmpeg failed with exit code %d: %s", e.ExitCode, e.Stderr)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "no validation errors"
	}
	if len(ve) == 1 {
		return ve[0].Message
	}
	return fmt.Sprintf("%s (and %d more errors)", ve[0].Message, len(ve)-1)
}

// LLMError represents an error from an LLM provider
type LLMError struct {
	Provider  string
	Model     string
	Message   string
	Code      string
	Retryable bool
}

func (e *LLMError) Error() string {
	return fmt.Sprintf("LLM error from %s (%s): %s", e.Provider, e.Model, e.Message)
}

// ConfigError represents a configuration error
type ConfigError struct {
	Field   string
	Value   string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error in field '%s': %s", e.Field, e.Message)
}

// WrapError wraps an error with additional context
func WrapError(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	var llmErr *LLMError
	if errors.As(err, &llmErr) {
		return llmErr.Retryable
	}

	// Network errors are generally retryable
	if errors.Is(err, ErrNetworkError) {
		return true
	}

	return false
}

// IsConfigurationError checks if an error is related to configuration
func IsConfigurationError(err error) bool {
	var configErr *ConfigError
	if errors.As(err, &configErr) {
		return true
	}

	return errors.Is(err, ErrConfigNotFound) ||
		errors.Is(err, ErrInvalidConfig) ||
		errors.Is(err, ErrProviderNotFound) ||
		errors.Is(err, ErrInvalidAPIKey)
}
