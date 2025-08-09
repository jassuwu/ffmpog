package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jassuwu/ffmpog/internal/core/config"
	"github.com/jassuwu/ffmpog/internal/core/ffmpeg"
	"github.com/jassuwu/ffmpog/internal/core/llm"
	"github.com/jassuwu/ffmpog/internal/core/parse"
	"github.com/jassuwu/ffmpog/internal/core/prompt"
	"github.com/jassuwu/ffmpog/pkg/shared"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

// CLI flags (bound at runtime)
var (
	flagQuery    = flag.String("q", "", "Natural language request (generate + explain)")
	flagExec     = flag.String("x", "", "Generate, explain, and execute command")
	flagValidate = flag.String("v", "", "Validate existing ffmpeg command and explain it")
	flagConfig   = flag.String("config", "", "Config file path")
	flagVersion  = flag.Bool("version", false, "Show version information")
)

func main() {
	// Custom "init" subcommand detection
	if len(os.Args) > 1 && os.Args[1] == "init" {
		var apiKey string
		initFlags := flag.NewFlagSet("init", flag.ExitOnError)
		initFlags.StringVar(&apiKey, "api-key", "", "Gemini API key (or set GEMINI_API_KEY env var)")
		_ = initFlags.Parse(os.Args[2:])
		if err := runInitSimple(apiKey); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	flag.Parse()
	if err := runCommand(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runCommand() error {
	// Handle version flag
	if *flagVersion {
		fmt.Printf("FFMPoG %s (commit: %s, built: %s)\n", version, commit, date)
		return nil
	}

	// Load configuration
	config, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize core components
	ffmpegManager, err := ffmpeg.New()
	if err != nil {
		return fmt.Errorf("failed to initialize ffmpeg: %w", err)
	}

	parser := parse.NewParser()
	// No local explainer; explanations come from LLM

	ctx := context.Background()

	// Handle different modes
	switch {
	case *flagValidate != "":
		// Validation via LLM
		if config.APIKey == "" {
			return fmt.Errorf("GEMINI_API_KEY not set. Export GEMINI_API_KEY or run 'ffmpog init --api-key <key>'")
		}
		llmManager, err := llm.NewManager(config)
		if err != nil {
			return fmt.Errorf("failed to initialize LLM: %w", err)
		}
		promptEngine := prompt.NewEngine(llmManager)
		showSpinner("Validating")
		err = handleValidate(ctx, *flagValidate, promptEngine)
		stopSpinner()
		return err
	case *flagQuery != "":
		// Initialize LLM for generation
		if config.APIKey == "" {
			return fmt.Errorf("GEMINI_API_KEY not set. Export GEMINI_API_KEY or run 'ffmpog init --api-key <key>'")
		}
		llmManager, err := llm.NewManager(config)
		if err != nil {
			return fmt.Errorf("failed to initialize LLM: %w", err)
		}
		promptEngine := prompt.NewEngine(llmManager)
		showSpinner("Generating")
		err = handleQuery(ctx, *flagQuery, promptEngine, ffmpegManager, parser)
		stopSpinner()
		return err
	case *flagExec != "":
		// Initialize LLM for generation and execution
		if config.APIKey == "" {
			return fmt.Errorf("GEMINI_API_KEY not set. Export GEMINI_API_KEY or run 'ffmpog init --api-key <key>'")
		}
		llmManager, err := llm.NewManager(config)
		if err != nil {
			return fmt.Errorf("failed to initialize LLM: %w", err)
		}
		promptEngine := prompt.NewEngine(llmManager)
		showSpinner("Generating & Executing")
		err = handleExec(ctx, *flagExec, promptEngine, ffmpegManager, parser)
		stopSpinner()
		return err
	default:
		// No flags provided: show help
		printHelp()
		return nil
	}
}

func handleQuery(ctx context.Context, query string, promptEngine *prompt.Engine, ffmpegManager *ffmpeg.Manager, parser *parse.Parser) error {
	// Generate command
	ffmpegInfo := ffmpegManager.GetInfo()
	cmd, err := promptEngine.GenerateCommand(ctx, query, ffmpegInfo)
	if err != nil {
		return fmt.Errorf("failed to generate command: %w", err)
	}

	// Print command
	fmt.Println(cmd.Raw)

	// Explain via LLM
	exps, _ := promptEngine.ExplainCommand(ctx, cmd.Raw)
	printExplanations(exps)
	return nil
}

func handleExec(ctx context.Context, query string, promptEngine *prompt.Engine, ffmpegManager *ffmpeg.Manager, parser *parse.Parser) error {
	// Generate command first
	ffmpegInfo := ffmpegManager.GetInfo()
	cmd, err := promptEngine.GenerateCommand(ctx, query, ffmpegInfo)
	if err != nil {
		return fmt.Errorf("failed to generate command: %w", err)
	}

	fmt.Printf("%s\n", cmd.Raw)

	// Explain via LLM
	exps, _ := promptEngine.ExplainCommand(ctx, cmd.Raw)
	printExplanations(exps)

	// Execute immediately
	fmt.Println("\nExecuting...")
	result, err := ffmpegManager.Execute(ctx, cmd.Raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
		if result != nil {
			fmt.Fprintf(os.Stderr, "Exit code: %d\n", result.ExitCode)
			if result.Stderr != "" {
				fmt.Fprintf(os.Stderr, "Error output:\n%s\n", result.Stderr)
			}
		}
		return err
	}

	fmt.Printf("Command completed successfully in %v\n", result.Duration)
	if result.Stdout != "" {
		fmt.Printf("Output:\n%s\n", result.Stdout)
	}

	return nil
}

func handleValidate(ctx context.Context, command string, promptEngine *prompt.Engine) error {
	// Validate via LLM
	v, err := promptEngine.ValidateCommand(ctx, command)
	if err != nil {
		return err
	}
	if v != nil && len(*v) == 0 {
		fmt.Println("✓ Command is valid")
	} else if v != nil {
		fmt.Println("✗ Command has issues:")
		for _, e := range *v {
			fmt.Printf("  - %s\n", e.Message)
		}
	}
	// Explain via LLM
	exps, _ := promptEngine.ExplainCommand(ctx, command)
	printExplanations(exps)
	return nil
}

func loadConfig() (*shared.Config, error) {
	// Create config manager
	configManager := config.NewManager(*flagConfig)

	// Load configuration
	cfg, err := configManager.Load()
	if err != nil {
		return nil, err
	}

	// Override with environment variables
	// Read commonly used Gemini key envs
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		cfg.APIKey = apiKey
	} else if apiKey := os.Getenv("GOOGLE_GENAI_API_KEY"); apiKey != "" {
		cfg.APIKey = apiKey
	} else if apiKey := os.Getenv("GOOGLE_API_KEY"); apiKey != "" {
		cfg.APIKey = apiKey
	}
	// Model is forced internally to gemini-2.0-flash; not stored in config

	return cfg, nil
}

func runInitSimple(apiKey string) error {
	cfgManager := config.NewManager("")
	cfg, err := cfgManager.Load()
	if err != nil {
		return err
	}

	// Resolve API key
	if apiKey == "" {
		apiKey = os.Getenv("GEMINI_API_KEY")
	}
	if apiKey == "" {
		return fmt.Errorf("no API key provided. Use --api-key or set GEMINI_API_KEY")
	}

	cfg.APIKey = apiKey

	if err := cfgManager.Save(cfg); err != nil {
		return err
	}

	fmt.Println("Configuration saved to", cfgManager.GetConfigPath())
	return nil
}

func printExplanations(explanations []shared.Explanation) {
	if len(explanations) == 0 {
		return
	}
	fmt.Println("\nExplanations:")
	for _, exp := range explanations {
		name := strings.TrimSpace(exp.Component)
		if name == "" {
			name = "component"
		}
		fmt.Printf("  %s: %s\n", name, exp.Description)
	}
}

func printHelp() {
	help := `FFMPoG - FFmpeg Made Plain or Gladly

Usage:
  ffmpog -q "<request>"    Generate and explain a command
  ffmpog -x "<request>"    Generate, explain, and execute
  ffmpog -v "<ffmpeg...>"  Validate and explain an existing command
  ffmpog init --api-key <key>   Initialize API key in ~/.config/ffmpog/config.json

Flags:
  -q string       Natural language request (generate + explain)
  -x string       Generate, explain, and execute command
  -v string       Validate existing ffmpeg command and explain it
  --config path   Config file path (optional)
  --version       Show version information
`
	fmt.Println(help)
}

// Simple terminal spinner for long-running LLM calls
var spinnerStop = make(chan struct{}, 1)

func showSpinner(label string) {
	go func() {
		frames := []rune{'|', '/', '-', '\\'}
		i := 0
		for {
			select {
			case <-spinnerStop:
				fmt.Printf("\r%s... done.        \n", label)
				return
			default:
				fmt.Printf("\r%s... %c", label, frames[i%len(frames)])
				i++
				time.Sleep(120 * time.Millisecond)
			}
		}
	}()
}

func stopSpinner() { spinnerStop <- struct{}{} }
