# FFMPoG — **F**Fmpeg **M**ade **P**lain **o**r **G**ladly

> A thin AI-assisted CLI that turns everyday English into ready-to-run `ffmpeg` commands.

![FFMPoG Demo](https://via.placeholder.com/800x400/7C3AED/FFFFFF?text=FFMPoG+Demo)

## Features

- 🤖 **Natural Language Processing** - Describe what you want in plain English
- ⚡ **Instant Command Generation** - Get valid ffmpeg commands in seconds
- 📖 **Explanations** - Understand each part of the generated command
- 🔧 **LLM Model** - Uses `gemini-2.0-flash` only
- ⚙️ **Command Validation** - Ensures generated commands are safe and valid
- 🎯 **Direct Execution** - Run commands directly from the interface

## Quick Start

### Installation

```bash
go install github.com/jassuwu/ffmpog@latest
```

### Prerequisites

- Go 1.22+ 
- `ffmpeg` installed and available in PATH
- Gemini API key (`GEMINI_API_KEY`, `GOOGLE_GENAI_API_KEY`, or `GOOGLE_API_KEY`)

### Basic Usage

```bash
# One-shot command generation
ffmpog -q "convert video.mp4 to gif"

# Generate and execute immediately
ffmpog -x "resize video to 1080p"

# Validate existing command
ffmpog -v "ffmpeg -i input.mp4 -vf scale=1280:720 output.mp4"
```

## Configuration

FFMPoG creates a configuration file at `~/.config/ffmpog/config.json`:

```json
{
  "api_key": "$GEMINI_API_KEY",
  "temperature": 0.1
}
```

### Environment Variables

- `GEMINI_API_KEY` or `GOOGLE_GENAI_API_KEY` or `GOOGLE_API_KEY` - API key (used if not set in config)

## Init

```bash
ffmpog init --api-key sk-...
# or
export GEMINI_API_KEY=sk-...
```

## Example Requests

- "convert video.mp4 to gif"
- "resize video to 1080p"
- "compress video for web"
- "extract audio from video"
- "trim video from 30 seconds to 2 minutes"
- "rotate video 90 degrees clockwise"
- "add subtitles to video"
- "merge two videos side by side"
- "speed up video 2x"
- "create thumbnail at 5 seconds"

## Keyboard Shortcuts

| Key      | Action                                   |
| -------- | ---------------------------------------- |
| `Enter`  | Generate command / Execute / Confirm     |
| `Tab`    | Toggle suggestions / Toggle explanations |
| `↑/↓`    | Navigate suggestions                     |
| `r`      | Run/Execute command                      |
| `c`      | Copy command to clipboard                |
| `?`      | Show/hide help                           |
| `ESC`    | Return to previous screen                |
| `Ctrl+C` | Quit application                         |
| `q`      | Quit from main screen                    |

## Development

```bash
# Clone the repository
git clone https://github.com/jassuwu/ffmpog
cd ffmpog

# Install dependencies
make deps

# Run in development mode
make run

# Build binary
make build

# Run tests
make test

# Lint code
make lint
```

## Architecture

```
cmd/ffmpog/          # Main entry point and CLI
internal/core/       # Core business logic
├── llm/            # LLM provider (Gemini 2.0 Flash)
├── prompt/         # Prompt engineering and templates
├── parse/          # Command parsing and validation
├── explain/        # Flag explanation system
├── ffmpeg/         # FFmpeg binary wrapper
└── config/         # Configuration management
pkg/shared/          # Shared types and utilities
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [FFmpeg](https://ffmpeg.org/) - The multimedia framework that makes this all possible
 

---

**FFMPoG** - Making video/audio processing accessible to everyone, one natural language command at a time! 🎬✨
