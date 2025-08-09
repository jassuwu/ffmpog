package shared

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// GetConfigDir returns the configuration directory for the application
func GetConfigDir() string {
	if configDir := os.Getenv("XDG_CONFIG_HOME"); configDir != "" {
		return filepath.Join(configDir, "ffmpog")
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".ffmpog"
	}

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(homeDir, ".config", "ffmpog")
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "ffmpog")
		}
		return filepath.Join(homeDir, ".config", "ffmpog")
	default:
		return filepath.Join(homeDir, ".config", "ffmpog")
	}
}

// GetConfigPath returns the full path to the configuration file
func GetConfigPath() string {
	return filepath.Join(GetConfigDir(), "config.json")
}

// EnsureConfigDir creates the configuration directory if it doesn't exist
func EnsureConfigDir() error {
	configDir := GetConfigDir()
	return os.MkdirAll(configDir, 0755)
}

// SanitizeFilename removes or replaces unsafe characters in filenames
func SanitizeFilename(filename string) string {
	// Replace unsafe characters with underscores
	unsafe := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	result := filename
	for _, char := range unsafe {
		result = strings.ReplaceAll(result, char, "_")
	}
	return result
}

// TruncateString truncates a string to a maximum length with ellipsis
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// GetOSInfo returns OS and architecture information
func GetOSInfo() (string, string) {
	return runtime.GOOS, runtime.GOARCH
}

// GetCPUCores returns the number of CPU cores
func GetCPUCores() int {
	return runtime.NumCPU()
}

// ContainsUnsafeChars checks if a string contains potentially unsafe shell characters
func ContainsUnsafeChars(s string) bool {
	unsafeChars := []string{";", "|", "&", "`", "$", "(", ")", "{", "}", "[", "]", "<", ">", "rm ", "sudo ", "su "}
	lowerS := strings.ToLower(s)

	for _, char := range unsafeChars {
		if strings.Contains(lowerS, char) {
			return true
		}
	}
	return false
}

// IsValidFFmpegCommand performs basic validation of an ffmpeg command
func IsValidFFmpegCommand(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return false
	}

	// Must start with ffmpeg
	if !strings.HasPrefix(cmd, "ffmpeg") {
		return false
	}

	// Must not contain unsafe characters
	if ContainsUnsafeChars(cmd) {
		return false
	}

	return true
}

// ExtractFileExtension extracts the file extension from a filename
func ExtractFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext != "" && ext[0] == '.' {
		return ext[1:]
	}
	return ext
}

// FormatDuration formats a duration in a human-readable way
func FormatDuration(d interface{}) string {
	switch v := d.(type) {
	case int64:
		if v < 1000 {
			return "< 1s"
		}
		return formatMilliseconds(v)
	case float64:
		if v < 1000 {
			return "< 1s"
		}
		return formatMilliseconds(int64(v))
	default:
		return "unknown"
	}
}

func formatMilliseconds(ms int64) string {
	seconds := ms / 1000
	if seconds < 60 {
		return "< 1m"
	}
	minutes := seconds / 60
	if minutes < 60 {
		return "< 1h"
	}
	return "≥ 1h"
}

// StringSliceContains checks if a string slice contains a specific string
func StringSliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// RemoveStringFromSlice removes a string from a slice
func RemoveStringFromSlice(slice []string, item string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}

// DeduplicateStrings removes duplicate strings from a slice
func DeduplicateStrings(slice []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(slice))

	for _, s := range slice {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}

	return result
}
