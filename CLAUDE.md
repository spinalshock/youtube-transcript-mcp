# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a YouTube Transcript MCP (Model Context Protocol) Server written in Go that provides tools for fetching YouTube video transcripts and metadata. The server uses `yt-dlp` for transcript extraction and implements rate limiting to avoid YouTube API restrictions.

## Architecture

### Core Components

- **MCP Server Implementation**: Built using `github.com/mark3labs/mcp-go`
- **Transcript Extraction**: Uses `yt-dlp` command-line tool with fallback language support
- **Metadata Extraction**: Web scraping using `github.com/anaskhan96/soup` for HTML parsing
- **Rate Limiting**: Random delays (1.5-3 seconds) between requests to avoid rate limits

### Key Files

- `main.go`: Main server implementation with all MCP handlers and core logic
- `main_test.go`: Test suite covering URL validation and core functionality
- `go.mod`/`go.sum`: Go module dependencies
- `README.md`: Comprehensive documentation
- `youtube-transcript-mcp`: Compiled binary (should be in .gitignore)

## Common Commands

### Development
- `go run main.go` - Run the server in development mode
- `go build -o youtube-transcript-mcp` - Build the production binary
- `go test -v` - Run all tests with verbose output
- `go test -cover` - Run tests with coverage report
- `go mod tidy` - Clean up dependencies

### Testing
- `go test -coverprofile=coverage.out && go tool cover -func=coverage.out` - Detailed coverage analysis
- `go test -race` - Run tests with race condition detection

### Building for Distribution
- `GOOS=linux GOARCH=amd64 go build -o youtube-transcript-mcp-linux` - Linux build
- `GOOS=windows GOARCH=amd64 go build -o youtube-transcript-mcp.exe` - Windows build
- `GOOS=darwin GOARCH=arm64 go build -o youtube-transcript-mcp-macos-arm64` - macOS ARM64 build

## Code Structure

### Main Functions

#### Core API Functions
- `getTranscript(url string) (string, error)`: Fetches transcript using yt-dlp
- `getVideoInfo(url string) (*VideoInfo, error)`: Extracts video metadata via web scraping
- `isYouTubeURL(url string) bool`: Validates YouTube URL format

#### Utility Functions  
- `parseVTTContent(content string) string`: Converts VTT subtitle format to plain text
- `formatDuration(seconds int) string`: Converts seconds to readable duration format
- `randomSleep(minMs, maxMs int)`: Implements rate limiting delays
- `min(a, b int) int`: Helper function for minimum value

#### MCP Handlers
- `handleGetTranscript(arguments map[string]interface{}) (interface{}, error)`
- `handleGetVideoInfo(arguments map[string]interface{}) (interface{}, error)`

### Data Structures
```go
type VideoInfo struct {
    Title    string `json:"title"`
    Channel  string `json:"channel"`
    Duration string `json:"duration"`
    URL      string `json:"url"`
}
```

## Dependencies

### Direct Dependencies
- `github.com/mark3labs/mcp-go v0.7.0`: MCP protocol implementation
- `github.com/anaskhan96/soup v1.2.5`: HTML parsing for metadata extraction

### System Dependencies
- `yt-dlp`: Must be installed and available in PATH for transcript extraction

### Indirect Dependencies
- `github.com/google/uuid v1.6.0`: UUID generation (via mcp-go)
- `golang.org/x/net`, `golang.org/x/text`: Network and text processing (via soup)

## Testing Strategy

### Current Test Coverage
- URL validation tests for both valid and invalid YouTube URLs
- Integration tests with real YouTube URLs (note: these make actual network requests)
- Coverage: ~77% (main function and some error paths not covered)

### Test Considerations
- Tests use real YouTube URLs and make actual network requests
- Rate limiting is active during tests, so they take significant time to run
- Some tests may fail due to network issues or YouTube changes

## Development Guidelines

### Error Handling
- Always validate YouTube URLs using `isYouTubeURL()` before processing
- Implement proper error wrapping with context
- Handle `yt-dlp` execution failures gracefully
- Provide meaningful error messages to MCP clients

### Rate Limiting
- All transcript requests include random delays via `randomSleep()`
- Delays are between 1.5-3 seconds to avoid rate limits
- Consider implementing more sophisticated rate limiting for high-volume usage

### Adding New Features
1. Add new tool definition in `main()` function
2. Implement handler function following the pattern `handleXxx(arguments map[string]interface{}) (interface{}, error)`
3. Add comprehensive tests
4. Update README.md documentation

## Deployment Considerations

### Binary Distribution
- Compile for target platforms using cross-compilation
- Ensure `yt-dlp` is available on target systems
- Consider creating installation scripts for different platforms

### MCP Integration
- Update Claude Desktop configuration to point to the correct binary path
- Ensure proper permissions on the binary (`chmod +x`)
- Consider adding binary to PATH for system-wide access

### Performance
- The server processes one request at a time (no concurrent processing)
- Each transcript request includes 1.5-3 second delays
- Memory usage is minimal as transcripts are streamed and not cached

## Security Considerations

### URL Validation
- All URLs are validated to ensure they are YouTube URLs before processing
- No arbitrary command execution beyond controlled `yt-dlp` usage

### Rate Limiting
- Built-in delays help avoid being blocked by YouTube
- No sensitive data is logged or stored

### Dependencies
- Keep dependencies updated for security patches
- Monitor `yt-dlp` updates as it's the primary external dependency

## Troubleshooting

### Common Issues
1. **`yt-dlp` not found**: Verify installation and PATH configuration
2. **Rate limiting**: YouTube may block requests; built-in delays help mitigate this
3. **No transcripts available**: Some videos don't have subtitles
4. **Network timeouts**: yt-dlp operations may timeout on slow connections

### Debug Mode
- The server logs operations to stderr
- Consider adding log levels for production use
- MCP protocol messages provide structured error information

## Future Enhancements

### Potential Features
- Caching layer for frequently requested transcripts
- Support for playlist processing
- Multiple language transcript extraction
- Integration with YouTube Data API for additional metadata

### Performance Improvements
- Concurrent request processing with proper rate limiting
- Connection pooling for HTTP requests  
- Transcript caching to reduce external API calls

### Monitoring
- Metrics collection for request rates and success rates
- Health check endpoints
- Structured logging with levels