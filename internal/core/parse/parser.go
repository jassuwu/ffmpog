package parse

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

// Parser handles parsing and validation of ffmpeg commands
type Parser struct {
	flagPatterns map[string]*regexp.Regexp
}

// NewParser creates a new command parser
func NewParser() *Parser {
	return &Parser{
		flagPatterns: initializeFlagPatterns(),
	}
}

// ParseCommand parses an ffmpeg command string into a structured representation
func (p *Parser) ParseCommand(command string) (*shared.FFmpegCommand, error) {
	// Basic validation
	if !shared.IsValidFFmpegCommand(command) {
		return nil, shared.ErrInvalidCommand
	}

	// Parse using shell word splitting for proper quote handling
	args, err := p.splitCommand(command)
	if err != nil {
		return &shared.FFmpegCommand{
			Raw:    command,
			Valid:  false,
			Errors: []string{"Failed to parse command: " + err.Error()},
		}, nil
	}

	if len(args) == 0 {
		return &shared.FFmpegCommand{
			Raw:    command,
			Valid:  false,
			Errors: []string{"Empty command"},
		}, nil
	}

	// Skip "ffmpeg" if it's the first argument
	if args[0] == "ffmpeg" {
		args = args[1:]
	}

	ffmpegCmd := &shared.FFmpegCommand{
		Raw:    command,
		Binary: "ffmpeg",
		Valid:  true,
	}

	// Parse arguments
	if err := p.parseArguments(args, ffmpegCmd); err != nil {
		ffmpegCmd.Valid = false
		ffmpegCmd.Errors = append(ffmpegCmd.Errors, err.Error())
	}

	// Validate the parsed command
	if err := p.validateParsedCommand(ffmpegCmd); err != nil {
		ffmpegCmd.Valid = false
		ffmpegCmd.Errors = append(ffmpegCmd.Errors, err.Error())
	}

	return ffmpegCmd, nil
}

// parseArguments parses the command arguments into structured components
func (p *Parser) parseArguments(args []string, cmd *shared.FFmpegCommand) error {
	i := 0

	for i < len(args) {
		arg := args[i]

		// Handle input files (-i flag)
		if arg == "-i" {
			if i+1 >= len(args) {
				return fmt.Errorf("missing input file after -i")
			}

			input := shared.InputSpec{
				Path: args[i+1],
			}

			// Try to determine format from extension
			if ext := shared.ExtractFileExtension(input.Path); ext != "" {
				input.Format = ext
			}

			cmd.Inputs = append(cmd.Inputs, input)
			i += 2
			continue
		}

		// Handle output files (anything that doesn't start with -)
		if !strings.HasPrefix(arg, "-") {
			output := shared.OutputSpec{
				Path: arg,
			}

			// Try to determine format from extension
			if ext := shared.ExtractFileExtension(output.Path); ext != "" {
				output.Format = ext
			}

			cmd.Outputs = append(cmd.Outputs, output)
			i++
			continue
		}

		// Handle flags
		flag := shared.Flag{
			Name: arg,
		}

		// Check if this flag expects a value
		if p.flagExpectsValue(arg) && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			flag.Value = args[i+1]
			i += 2
		} else {
			i++
		}

		// Categorize the flag
		category := p.categorizeFlag(arg)
		flag.Category = category

		// Add to appropriate category
		if category == shared.ExplanationCategoryFilter {
			p.parseFilter(flag, cmd)
		} else {
			cmd.GlobalFlags = append(cmd.GlobalFlags, flag)
		}
	}

	return nil
}

// parseFilter parses filter specifications
func (p *Parser) parseFilter(flag shared.Flag, cmd *shared.FFmpegCommand) {
	if flag.Name == "-vf" || flag.Name == "-af" {
		// Parse filter chain
		filters := p.parseFilterChain(flag.Value)
		cmd.Filters = append(cmd.Filters, filters...)
	}

	// Also add as a global flag
	cmd.GlobalFlags = append(cmd.GlobalFlags, flag)
}

// parseFilterChain parses a filter chain string
func (p *Parser) parseFilterChain(filterStr string) []shared.FilterSpec {
	var filters []shared.FilterSpec

	// Simple parsing - split on commas (doesn't handle complex filter graphs)
	parts := strings.Split(filterStr, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		filter := shared.FilterSpec{
			Name:       part,
			Parameters: make(map[string]string),
		}

		// Parse filter parameters (name=value:name2=value2)
		if strings.Contains(part, "=") {
			p.parseFilterParameters(part, &filter)
		}

		filters = append(filters, filter)
	}

	return filters
}

// parseFilterParameters parses filter parameters
func (p *Parser) parseFilterParameters(filterStr string, filter *shared.FilterSpec) {
	// Extract filter name and parameters
	if idx := strings.Index(filterStr, "="); idx > 0 {
		filter.Name = filterStr[:idx]
		paramStr := filterStr[idx+1:]

		// Parse key=value pairs separated by :
		pairs := strings.Split(paramStr, ":")
		for _, pair := range pairs {
			if kv := strings.SplitN(pair, "=", 2); len(kv) == 2 {
				filter.Parameters[kv[0]] = kv[1]
			}
		}
	}
}

// validateParsedCommand validates the parsed command structure
func (p *Parser) validateParsedCommand(cmd *shared.FFmpegCommand) error {
	var errors []string

	// Check for required inputs
	if len(cmd.Inputs) == 0 {
		errors = append(errors, "No input files specified")
	}

	// Check for outputs
	if len(cmd.Outputs) == 0 {
		errors = append(errors, "No output files specified")
	}

	// Validate input files exist (basic check)
	for _, input := range cmd.Inputs {
		if input.Path == "" {
			errors = append(errors, "Empty input file path")
		}
	}

	// Validate output paths
	for _, output := range cmd.Outputs {
		if output.Path == "" {
			errors = append(errors, "Empty output file path")
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation errors: %s", strings.Join(errors, "; "))
	}

	return nil
}

// flagExpectsValue determines if a flag expects a value
func (p *Parser) flagExpectsValue(flag string) bool {
	// Flags that don't expect values
	noValueFlags := map[string]bool{
		"-an":      true, // no audio
		"-vn":      true, // no video
		"-sn":      true, // no subtitle
		"-dn":      true, // no data
		"-y":       true, // overwrite
		"-n":       true, // no overwrite
		"-v":       true, // verbose (when used without level)
		"-stats":   true, // show stats
		"-nostats": true, // no stats
	}

	return !noValueFlags[flag]
}

// categorizeFlag categorizes a flag for organization
func (p *Parser) categorizeFlag(flag string) string {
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

// initializeFlagPatterns initializes regex patterns for flag validation
func initializeFlagPatterns() map[string]*regexp.Regexp {
	patterns := make(map[string]*regexp.Regexp)

	// Time format pattern (HH:MM:SS or seconds)
	patterns["time"] = regexp.MustCompile(`^(\d+:)?\d+:\d+(\.\d+)?$|^\d+(\.\d+)?$`)

	// Video size pattern (WxH)
	patterns["size"] = regexp.MustCompile(`^\d+x\d+$`)

	// Bitrate pattern (number followed by k, M, etc.)
	patterns["bitrate"] = regexp.MustCompile(`^\d+[kKmMgG]?$`)

	// CRF value (0-51)
	patterns["crf"] = regexp.MustCompile(`^([0-4]?\d|5[01])$`)

	return patterns
}

// splitCommand parses a command string into arguments
func (p *Parser) splitCommand(command string) ([]string, error) {
	// Simple split on spaces for now
	// TODO: Implement proper shell parsing with quotes handling
	args := strings.Fields(command)
	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	return args, nil
}

// ValidateFlag validates a specific flag value
func (p *Parser) ValidateFlag(flag, value string) error {
	switch flag {
	case "-ss", "-t", "-to":
		if !p.flagPatterns["time"].MatchString(value) {
			return fmt.Errorf("invalid time format for %s: %s", flag, value)
		}
	case "-s":
		if !p.flagPatterns["size"].MatchString(value) {
			return fmt.Errorf("invalid size format for %s: %s", flag, value)
		}
	case "-b:v", "-b:a", "-maxrate", "-minrate":
		if !p.flagPatterns["bitrate"].MatchString(value) {
			return fmt.Errorf("invalid bitrate format for %s: %s", flag, value)
		}
	case "-crf":
		if !p.flagPatterns["crf"].MatchString(value) {
			return fmt.Errorf("invalid CRF value for %s: %s (must be 0-51)", flag, value)
		}
	}

	return nil
}

// ExtractPlaceholders finds placeholder filenames in the command
func (p *Parser) ExtractPlaceholders(cmd *shared.FFmpegCommand) []string {
	var placeholders []string

	placeholderPatterns := []string{
		"input", "output", "INPUT", "OUTPUT",
		"input.mp4", "output.mp4", "video.mp4",
		"input.mov", "output.mov", "video.mov",
		"input.avi", "output.avi", "video.avi",
	}

	// Check inputs
	for _, input := range cmd.Inputs {
		for _, pattern := range placeholderPatterns {
			if strings.Contains(input.Path, pattern) {
				placeholders = append(placeholders, input.Path)
				break
			}
		}
	}

	// Check outputs
	for _, output := range cmd.Outputs {
		for _, pattern := range placeholderPatterns {
			if strings.Contains(output.Path, pattern) {
				placeholders = append(placeholders, output.Path)
				break
			}
		}
	}

	return shared.DeduplicateStrings(placeholders)
}

// SuggestCorrections suggests corrections for common command issues
func (p *Parser) SuggestCorrections(cmd *shared.FFmpegCommand) []string {
	var suggestions []string

	// Check for common issues
	if len(cmd.Inputs) == 0 {
		suggestions = append(suggestions, "Add an input file with -i input.mp4")
	}

	if len(cmd.Outputs) == 0 {
		suggestions = append(suggestions, "Add an output file like output.mp4")
	}

	// Check for missing codecs when format is specified
	for _, output := range cmd.Outputs {
		if output.Format != "" && !p.hasVideoCodec(cmd) && !p.hasAudioOnly(cmd) {
			suggestions = append(suggestions, "Consider adding video codec with -c:v libx264")
		}
	}

	return suggestions
}

// hasVideoCodec checks if the command has a video codec specified
func (p *Parser) hasVideoCodec(cmd *shared.FFmpegCommand) bool {
	for _, flag := range cmd.GlobalFlags {
		if flag.Name == "-c:v" || flag.Name == "-vcodec" {
			return true
		}
	}
	return false
}

// hasAudioOnly checks if this is an audio-only operation
func (p *Parser) hasAudioOnly(cmd *shared.FFmpegCommand) bool {
	for _, flag := range cmd.GlobalFlags {
		if flag.Name == "-vn" {
			return true
		}
	}
	return false
}
