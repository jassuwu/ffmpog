package explain

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

//go:embed data/ffmpeg_flags.json
var ffmpegFlagsData []byte

// FlagDoc represents documentation for an ffmpeg flag
type FlagDoc struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Examples    []string `json:"examples,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	ValueType   string   `json:"value_type,omitempty"`
}

// Explainer provides explanations for ffmpeg commands and flags
type Explainer struct {
	flagDocs map[string]FlagDoc
}

// NewExplainer creates a new explainer instance
func NewExplainer() (*Explainer, error) {
	e := &Explainer{
		flagDocs: make(map[string]FlagDoc),
	}

	if err := e.loadFlagDocs(); err != nil {
		// If embedded docs fail to load, use built-in docs
		e.loadBuiltinDocs()
	}

	return e, nil
}

// loadFlagDocs loads flag documentation from embedded JSON
func (e *Explainer) loadFlagDocs() error {
	var docs []FlagDoc
	if err := json.Unmarshal(ffmpegFlagsData, &docs); err != nil {
		return err
	}

	for _, doc := range docs {
		e.flagDocs[doc.Name] = doc

		// Also index by aliases
		for _, alias := range doc.Aliases {
			e.flagDocs[alias] = doc
		}
	}

	return nil
}

// loadBuiltinDocs loads built-in documentation as fallback
func (e *Explainer) loadBuiltinDocs() {
	builtinDocs := []FlagDoc{
		{
			Name:        "-i",
			Description: "Input file. Specify the input file or stream.",
			Category:    shared.ExplanationCategoryInput,
			Examples:    []string{"-i input.mp4", "-i /path/to/video.mov"},
			ValueType:   "filename",
		},
		{
			Name:        "-c:v",
			Description: "Video codec. Specifies the video encoder to use.",
			Category:    shared.ExplanationCategoryCodec,
			Examples:    []string{"-c:v libx264", "-c:v libx265", "-c:v copy"},
			Aliases:     []string{"-vcodec"},
			ValueType:   "codec_name",
		},
		{
			Name:        "-c:a",
			Description: "Audio codec. Specifies the audio encoder to use.",
			Category:    shared.ExplanationCategoryCodec,
			Examples:    []string{"-c:a aac", "-c:a libmp3lame", "-c:a copy"},
			Aliases:     []string{"-acodec"},
			ValueType:   "codec_name",
		},
		{
			Name:        "-vf",
			Description: "Video filter. Applies video filters to the input.",
			Category:    shared.ExplanationCategoryFilter,
			Examples:    []string{"-vf scale=1280:720", "-vf \"fps=30,scale=1920:1080\""},
			ValueType:   "filter_chain",
		},
		{
			Name:        "-af",
			Description: "Audio filter. Applies audio filters to the input.",
			Category:    shared.ExplanationCategoryFilter,
			Examples:    []string{"-af volume=0.5", "-af \"highpass=f=200\""},
			ValueType:   "filter_chain",
		},
		{
			Name:        "-f",
			Description: "Output format. Forces the output format.",
			Category:    shared.ExplanationCategoryFormat,
			Examples:    []string{"-f mp4", "-f webm", "-f gif"},
			ValueType:   "format_name",
		},
		{
			Name:        "-crf",
			Description: "Constant Rate Factor. Controls video quality (0-51, lower = better quality).",
			Category:    shared.ExplanationCategoryCodec,
			Examples:    []string{"-crf 23", "-crf 18", "-crf 28"},
			ValueType:   "number",
		},
		{
			Name:        "-b:v",
			Description: "Video bitrate. Sets the target video bitrate.",
			Category:    shared.ExplanationCategoryCodec,
			Examples:    []string{"-b:v 1M", "-b:v 500k", "-b:v 2000k"},
			ValueType:   "bitrate",
		},
		{
			Name:        "-b:a",
			Description: "Audio bitrate. Sets the target audio bitrate.",
			Category:    shared.ExplanationCategoryCodec,
			Examples:    []string{"-b:a 128k", "-b:a 192k", "-b:a 320k"},
			ValueType:   "bitrate",
		},
		{
			Name:        "-ss",
			Description: "Start time. Seeks to the specified time position.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-ss 30", "-ss 00:01:30", "-ss 90.5"},
			ValueType:   "time",
		},
		{
			Name:        "-t",
			Description: "Duration. Limits the duration of the output.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-t 60", "-t 00:02:00", "-t 120.5"},
			ValueType:   "time",
		},
		{
			Name:        "-to",
			Description: "End time. Stops encoding at the specified time.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-to 120", "-to 00:03:00"},
			ValueType:   "time",
		},
		{
			Name:        "-s",
			Description: "Video size. Sets the frame size (WxH).",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-s 1920x1080", "-s 1280x720", "-s 640x480"},
			ValueType:   "size",
		},
		{
			Name:        "-r",
			Description: "Frame rate. Sets the frame rate in fps.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-r 30", "-r 24", "-r 60"},
			ValueType:   "number",
		},
		{
			Name:        "-an",
			Description: "Disable audio. Removes audio from the output.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-an"},
			ValueType:   "none",
		},
		{
			Name:        "-vn",
			Description: "Disable video. Removes video from the output.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-vn"},
			ValueType:   "none",
		},
		{
			Name:        "-y",
			Description: "Overwrite output files without asking.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-y"},
			ValueType:   "none",
		},
		{
			Name:        "-n",
			Description: "Never overwrite output files.",
			Category:    shared.ExplanationCategoryGlobal,
			Examples:    []string{"-n"},
			ValueType:   "none",
		},
	}

	for _, doc := range builtinDocs {
		e.flagDocs[doc.Name] = doc
		for _, alias := range doc.Aliases {
			e.flagDocs[alias] = doc
		}
	}
}

// ExplainCommand generates explanations for an ffmpeg command
func (e *Explainer) ExplainCommand(cmd *shared.FFmpegCommand) []shared.Explanation {
	var explanations []shared.Explanation

	// Explain inputs
	for i, input := range cmd.Inputs {
		explanations = append(explanations, shared.Explanation{
			Component:   fmt.Sprintf("Input %d", i+1),
			Description: fmt.Sprintf("Input file: %s", input.Path),
			Category:    shared.ExplanationCategoryInput,
			Example:     input.Path,
		})
	}

	// Explain outputs
	for i, output := range cmd.Outputs {
		explanations = append(explanations, shared.Explanation{
			Component:   fmt.Sprintf("Output %d", i+1),
			Description: fmt.Sprintf("Output file: %s", output.Path),
			Category:    shared.ExplanationCategoryOutput,
			Example:     output.Path,
		})
	}

	// Explain flags
	for _, flag := range cmd.GlobalFlags {
		if explanation := e.ExplainFlag(flag.Name, flag.Value); explanation != nil {
			explanations = append(explanations, *explanation)
		}
	}

	// Explain filters
	for _, filter := range cmd.Filters {
		explanations = append(explanations, shared.Explanation{
			Component:   filter.Name,
			Description: e.explainFilter(filter),
			Category:    shared.ExplanationCategoryFilter,
			Example:     filter.Name,
		})
	}

	return explanations
}

// ExplainFlag generates an explanation for a specific flag
func (e *Explainer) ExplainFlag(flag, value string) *shared.Explanation {
	doc, exists := e.flagDocs[flag]
	if !exists {
		return &shared.Explanation{
			Component:   flag,
			Description: fmt.Sprintf("Unknown flag: %s", flag),
			Category:    shared.ExplanationCategoryGlobal,
		}
	}

	description := doc.Description
	if value != "" {
		description += fmt.Sprintf(" (Value: %s)", value)
	}

	return &shared.Explanation{
		Component:     flag,
		Description:   description,
		Category:      doc.Category,
		Example:       e.getExampleForFlag(doc, value),
		Documentation: e.getDocumentationLink(flag),
	}
}

// explainFilter generates an explanation for a filter
func (e *Explainer) explainFilter(filter shared.FilterSpec) string {
	// Built-in filter explanations
	filterDocs := map[string]string{
		"scale":     "Resize video to specified dimensions",
		"fps":       "Change frame rate of video",
		"crop":      "Crop video to specified area",
		"rotate":    "Rotate video by specified angle",
		"transpose": "Transpose video (rotate/flip)",
		"hflip":     "Flip video horizontally",
		"vflip":     "Flip video vertically",
		"volume":    "Adjust audio volume",
		"highpass":  "Apply high-pass audio filter",
		"lowpass":   "Apply low-pass audio filter",
		"loudnorm":  "Normalize audio loudness",
		"overlay":   "Overlay one video on another",
		"concat":    "Concatenate multiple inputs",
		"hstack":    "Stack videos horizontally",
		"vstack":    "Stack videos vertically",
	}

	if desc, exists := filterDocs[filter.Name]; exists {
		if len(filter.Parameters) > 0 {
			var params []string
			for k, v := range filter.Parameters {
				params = append(params, fmt.Sprintf("%s=%s", k, v))
			}
			return fmt.Sprintf("%s (%s)", desc, strings.Join(params, ", "))
		}
		return desc
	}

	return fmt.Sprintf("Filter: %s", filter.Name)
}

// getExampleForFlag returns an appropriate example for a flag
func (e *Explainer) getExampleForFlag(doc FlagDoc, value string) string {
	if value != "" {
		return fmt.Sprintf("%s %s", doc.Name, value)
	}

	if len(doc.Examples) > 0 {
		return doc.Examples[0]
	}

	return doc.Name
}

// getDocumentationLink returns a documentation link for a flag
func (e *Explainer) getDocumentationLink(flag string) string {
	// Remove leading dash for URL
	cleanFlag := strings.TrimPrefix(flag, "-")
	return fmt.Sprintf("https://ffmpeg.org/ffmpeg.html#%s", cleanFlag)
}

// GetFlagSuggestions returns suggestions for similar flags
func (e *Explainer) GetFlagSuggestions(partialFlag string) []string {
	var suggestions []string
	partialLower := strings.ToLower(partialFlag)

	for flag := range e.flagDocs {
		if strings.Contains(strings.ToLower(flag), partialLower) {
			suggestions = append(suggestions, flag)
		}
	}

	return suggestions
}

// GetFlagsByCategory returns flags grouped by category
func (e *Explainer) GetFlagsByCategory() map[string][]string {
	categories := make(map[string][]string)

	for flag, doc := range e.flagDocs {
		categories[doc.Category] = append(categories[doc.Category], flag)
	}

	return categories
}

// ValidateFilterSyntax validates filter syntax
func (e *Explainer) ValidateFilterSyntax(filterStr string) []string {
	var errors []string

	// Basic validation
	if strings.Contains(filterStr, ",,") {
		errors = append(errors, "Double commas in filter chain")
	}

	if strings.HasPrefix(filterStr, ",") || strings.HasSuffix(filterStr, ",") {
		errors = append(errors, "Filter chain starts or ends with comma")
	}

	// Check for unmatched quotes
	if strings.Count(filterStr, "\"")%2 != 0 {
		errors = append(errors, "Unmatched quotes in filter")
	}

	return errors
}

// GetCommonPatterns returns common ffmpeg command patterns
func (e *Explainer) GetCommonPatterns() map[string]string {
	return map[string]string{
		"Convert to MP4":    "ffmpeg -i input.{ext} -c:v libx264 -c:a aac output.mp4",
		"Extract Audio":     "ffmpeg -i input.{ext} -vn -acodec copy output.{audio_ext}",
		"Resize Video":      "ffmpeg -i input.{ext} -vf scale={width}:{height} output.{ext}",
		"Compress Video":    "ffmpeg -i input.{ext} -c:v libx264 -crf 28 output.{ext}",
		"Create GIF":        "ffmpeg -i input.{ext} -vf \"fps=10,scale=320:-1\" output.gif",
		"Trim Video":        "ffmpeg -i input.{ext} -ss {start} -t {duration} -c copy output.{ext}",
		"Add Subtitles":     "ffmpeg -i input.{ext} -i subtitles.srt -c copy output.{ext}",
		"Rotate Video":      "ffmpeg -i input.{ext} -vf \"transpose=1\" output.{ext}",
		"Merge Audio/Video": "ffmpeg -i video.{ext} -i audio.{ext} -c copy output.{ext}",
		"Speed Up Video":    "ffmpeg -i input.{ext} -filter:v \"setpts=0.5*PTS\" output.{ext}",
	}
}
