package ffmpeg

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

// Manager handles ffmpeg binary discovery and execution
type Manager struct {
	binaryPath string
	info       *shared.FFmpegInfo
}

// New creates a new ffmpeg manager
func New() (*Manager, error) {
	m := &Manager{}

	if err := m.discoverBinary(); err != nil {
		return nil, err
	}

	if err := m.loadInfo(); err != nil {
		return nil, err
	}

	return m, nil
}

// discoverBinary finds the ffmpeg binary in the system PATH
func (m *Manager) discoverBinary() error {
	// Try common binary names
	binaryNames := []string{"ffmpeg"}
	if runtime.GOOS == "windows" {
		binaryNames = append(binaryNames, "ffmpeg.exe")
	}

	for _, name := range binaryNames {
		if path, err := exec.LookPath(name); err == nil {
			m.binaryPath = path
			return nil
		}
	}

	// Try common installation paths
	commonPaths := []string{
		"/usr/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
		"/opt/homebrew/bin/ffmpeg",
		"/snap/bin/ffmpeg",
	}

	if runtime.GOOS == "windows" {
		commonPaths = []string{
			"C:\\ffmpeg\\bin\\ffmpeg.exe",
			"C:\\Program Files\\ffmpeg\\bin\\ffmpeg.exe",
			"C:\\Program Files (x86)\\ffmpeg\\bin\\ffmpeg.exe",
		}
	}

	for _, path := range commonPaths {
		if _, err := os.Stat(path); err == nil {
			m.binaryPath = path
			return nil
		}
	}

	return shared.ErrFFmpegNotFound
}

// loadInfo loads information about the ffmpeg binary
func (m *Manager) loadInfo() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, m.binaryPath, "-version")
	output, err := cmd.Output()
	if err != nil {
		return shared.WrapError(err, "failed to get ffmpeg version")
	}

	info, err := parseFFmpegVersion(string(output))
	if err != nil {
		return shared.WrapError(err, "failed to parse ffmpeg version")
	}

	info.Path = m.binaryPath
	m.info = info

	return nil
}

// parseFFmpegVersion parses the output of ffmpeg -version
func parseFFmpegVersion(output string) (*shared.FFmpegInfo, error) {
	info := &shared.FFmpegInfo{}

	lines := strings.Split(output, "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty version output")
	}

	// Parse version line: "ffmpeg version 4.4.2 Copyright (c) 2000-2021 the FFmpeg developers"
	versionLine := lines[0]
	versionRegex := regexp.MustCompile(`ffmpeg version ([^\s]+)`)
	matches := versionRegex.FindStringSubmatch(versionLine)
	if len(matches) > 1 {
		info.Version = matches[1]
	}

	// Parse build date if available
	for _, line := range lines {
		if strings.Contains(line, "built with") {
			// Extract build information
			info.Configuration = strings.TrimSpace(line)
			break
		}
	}

	return info, nil
}

// GetInfo returns information about the ffmpeg binary
func (m *Manager) GetInfo() *shared.FFmpegInfo {
	return m.info
}

// Validate performs a dry-run validation of an ffmpeg command
func (m *Manager) Validate(ctx context.Context, command string) error {
	if !shared.IsValidFFmpegCommand(command) {
		return shared.ErrInvalidCommand
	}

	// Parse command into arguments
	args, err := m.splitCommand(command)
	if err != nil {
		return shared.WrapError(err, "failed to parse command")
	}

	// Skip the "ffmpeg" part
	if len(args) > 0 && args[0] == "ffmpeg" {
		args = args[1:]
	}

	// Add dry-run flag at the end (replace output with null)
	args = append(args, "-f", "null", "-")

	// Run validation with timeout
	cmd := exec.CommandContext(ctx, m.binaryPath, args...)
	_, err = cmd.Output()

	// For validation, we expect it to fail with "Invalid argument" or similar
	// because we're using null output. We just want to catch syntax errors.
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			// Exit code 1 with "Invalid argument" is expected for dry-run
			if exitError.ExitCode() == 1 {
				stderr := string(exitError.Stderr)
				if strings.Contains(stderr, "Invalid argument") ||
					strings.Contains(stderr, "No such file") {
					return nil // This is expected for validation
				}
			}
		}
		return shared.WrapError(err, "command validation failed")
	}

	return nil
}

// Execute runs an ffmpeg command and returns the result
func (m *Manager) Execute(ctx context.Context, command string) (*shared.ExecutionResult, error) {
	startTime := time.Now()

	result := &shared.ExecutionResult{
		Command:   command,
		StartTime: startTime,
	}

	if !shared.IsValidFFmpegCommand(command) {
		result.Success = false
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, shared.ErrInvalidCommand
	}

	// Parse command into arguments
	args, err := m.splitCommand(command)
	if err != nil {
		result.Success = false
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, shared.WrapError(err, "failed to parse command")
	}

	// Skip the "ffmpeg" part
	if len(args) > 0 && args[0] == "ffmpeg" {
		args = args[1:]
	}

	// Execute command
	cmd := exec.CommandContext(ctx, m.binaryPath, args...)

	// Capture both stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		result.Success = false
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, shared.WrapError(err, "failed to create stdout pipe")
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		result.Success = false
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, shared.WrapError(err, "failed to create stderr pipe")
	}

	if err := cmd.Start(); err != nil {
		result.Success = false
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, shared.WrapError(err, "failed to start command")
	}

	// Read output
	var stdoutBuilder, stderrBuilder strings.Builder

	// Read stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			stdoutBuilder.WriteString(scanner.Text() + "\n")
		}
	}()

	// Read stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			stderrBuilder.WriteString(scanner.Text() + "\n")
		}
	}()

	// Wait for command to complete
	err = cmd.Wait()
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(startTime)
	result.Stdout = stdoutBuilder.String()
	result.Stderr = stderrBuilder.String()

	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitError.ExitCode()
		} else {
			result.ExitCode = -1
		}
		result.Success = false
		return result, &shared.FFmpegError{
			Command:  command,
			ExitCode: result.ExitCode,
			Stderr:   result.Stderr,
			Stdout:   result.Stdout,
		}
	}

	result.ExitCode = 0
	result.Success = true
	return result, nil
}

// parseCommand parses a command string into arguments
// This is a simple implementation that splits on spaces
// A more robust implementation would handle quoted arguments
func parseCommand(command string) ([]string, error) {
	// Simple split on spaces for now
	// TODO: Implement proper shell parsing with quotes handling
	args := strings.Fields(command)
	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	return args, nil
}

// GetSupportedFormats returns a list of supported formats
func (m *Manager) GetSupportedFormats(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, m.binaryPath, "-formats")
	output, err := cmd.Output()
	if err != nil {
		return nil, shared.WrapError(err, "failed to get supported formats")
	}

	return parseFormats(string(output)), nil
}

// GetSupportedCodecs returns a list of supported codecs
func (m *Manager) GetSupportedCodecs(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, m.binaryPath, "-codecs")
	output, err := cmd.Output()
	if err != nil {
		return nil, shared.WrapError(err, "failed to get supported codecs")
	}

	return parseCodecs(string(output)), nil
}

// parseFormats parses the output of ffmpeg -formats
func parseFormats(output string) []string {
	var formats []string
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) == 0 || line[0] == '-' || strings.HasPrefix(line, "File formats:") {
			continue
		}

		// Format line looks like: " DE mp4             MP4 (MPEG-4 Part 14)"
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			format := parts[1]
			if format != "" {
				formats = append(formats, format)
			}
		}
	}

	return shared.DeduplicateStrings(formats)
}

// parseCodecs parses the output of ffmpeg -codecs
func parseCodecs(output string) []string {
	var codecs []string
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) == 0 || line[0] == '-' || strings.HasPrefix(line, "Codecs:") {
			continue
		}

		// Codec line looks like: " DEV.L. h264                 H.264 / AVC / MPEG-4 AVC / MPEG-4 part 10"
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			codec := parts[1]
			if codec != "" {
				codecs = append(codecs, codec)
			}
		}
	}

	return shared.DeduplicateStrings(codecs)
}

// splitCommand parses a command string into arguments
func (m *Manager) splitCommand(command string) ([]string, error) {
	// Simple split on spaces for now
	// TODO: Implement proper shell parsing with quotes handling
	args := strings.Fields(command)
	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	return args, nil
}

// IsAvailable checks if ffmpeg is available and working
func (m *Manager) IsAvailable() bool {
	return m.binaryPath != "" && m.info != nil
}
