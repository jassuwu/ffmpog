package llm

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/jassuwu/ffmpog/pkg/shared"
	"google.golang.org/genai"
)

// Manager is a minimal Gemini-only LLM manager
type Manager struct {
	config *shared.Config
}

// NewManager initializes the Gemini client environment
func NewManager(config *shared.Config) (*Manager, error) {
	if strings.TrimSpace(config.APIKey) != "" {
		_ = os.Setenv("GEMINI_API_KEY", config.APIKey)
		// Set common alternate env names to satisfy different environments
		_ = os.Setenv("GOOGLE_GENAI_API_KEY", config.APIKey)
		_ = os.Setenv("GOOGLE_API_KEY", config.APIKey)
	}
	return &Manager{config: config}, nil
}

// Generate calls Gemini to produce a single-line ffmpeg command
func (m *Manager) Generate(ctx context.Context, prompt string) (*shared.LLMResponse, error) {
	start := time.Now()

	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		return nil, &shared.LLMError{Provider: shared.ProviderGemini, Model: shared.ModelGeminiFlash, Message: err.Error()}
	}

	full := "Output ONLY a single ffmpeg command line. " + prompt
	res, err := client.Models.GenerateContent(ctx, shared.ModelGeminiFlash, genai.Text(full), nil)
	if err != nil {
		return nil, &shared.LLMError{Provider: shared.ProviderGemini, Model: shared.ModelGeminiFlash, Message: err.Error()}
	}

	t, _ := res.Text()
	text := strings.TrimSpace(t)

	return &shared.LLMResponse{
		Text:     text,
		Provider: shared.ProviderGemini,
		Model:    shared.ModelGeminiFlash,
		Latency:  time.Since(start),
	}, nil
}

// GetProviderInfo reports provider and model to satisfy prompt.Engine's interface
func (m *Manager) GetProviderInfo() (string, string, error) {
	return shared.ProviderGemini, shared.ModelGeminiFlash, nil
}
