package transcript

import (
	"context"
	"math/rand"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"youtube-transcript-mcp/internal/config"
	"youtube-transcript-mcp/internal/logger"
	"youtube-transcript-mcp/internal/validation"
	"youtube-transcript-mcp/pkg/types"
)

// randomSleep implements rate limiting with random delays
func randomSleep(minMs, maxMs int) {
	if minMs >= maxMs {
		maxMs = minMs + 1
	}
	duration := minMs + rand.Intn(maxMs-minMs)
	logger.Debugf("Sleeping for %d ms to avoid rate limits", duration)
	time.Sleep(time.Duration(duration) * time.Millisecond)
}

// ExtractTranscript fetches transcript from YouTube URL using yt-dlp
// Implements Points 1, 2, and 4: URL validation, execution timeouts, and resource limits
func ExtractTranscript(url string) (string, error) {
	// Point 1: Validate URL to prevent command injection
	if err := validation.ValidateYouTubeURL(url); err != nil {
		return "", err
	}

	// Rate limiting
	randomSleep(config.MinRateLimitMs, config.MaxRateLimitMs)

	logger.Infof("Fetching transcript using yt-dlp for URL: %s", url)

	// Create a temporary directory for yt-dlp output with proper permissions
	tmpDir, err := os.MkdirTemp("", "yt-transcript-*")
	if err != nil {
		return "", types.NewExtractorError(types.ErrorGeneral, "Failed to create temp directory", err)
	}
	defer os.RemoveAll(tmpDir)

	// Point 4: Set restrictive permissions on temp directory
	if err := os.Chmod(tmpDir, config.TempDirPermissions); err != nil {
		logger.Warnf("Failed to set temp dir permissions: %v", err)
	}

	// Point 2: Set timeout context to prevent hanging
	ctx, cancel := context.WithTimeout(context.Background(), config.MaxExecutionTime)
	defer cancel()

	// Try to get subtitles with yt-dlp (conservative approach)
	cmd := exec.CommandContext(ctx,
		"yt-dlp",
		"--write-auto-subs",    // Only auto-generated to reduce rate limits
		"--sub-lang", "en",     // Start with English
		"--sub-format", "vtt",  // VTT format is easier to parse
		"--skip-download",      // Don't download video
		"--output", tmpDir+"/%(title)s.%(ext)s",
		url)

	logger.Debugf("Running yt-dlp command: %s", cmd.String())

	// Capture both stdout and stderr for debugging
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debugf("yt-dlp command failed: %v", err)
		logger.Debugf("yt-dlp output: %s", string(output))

		// Classify the error type for better error handling
		if ctx.Err() == context.DeadlineExceeded {
			return "", types.NewExtractorError(types.ErrorTimeout, "Request timeout - video may be too long or network issues", err)
		}

		// Check for rate limiting
		if strings.Contains(string(output), "429") || strings.Contains(strings.ToLower(string(output)), "rate limit") {
			return "", types.NewExtractorError(types.ErrorRateLimit, "YouTube rate limiting detected", err)
		}

		// Try with any available language as fallback
		logger.Infof("Retrying with any available language...")
		randomSleep(config.MinRateLimitMs+1000, config.MaxRateLimitMs+1000) // Longer delay for retry

		// Create new context for retry
		ctx, cancel = context.WithTimeout(context.Background(), config.MaxExecutionTime)
		defer cancel()

		cmd = exec.CommandContext(ctx,
			"yt-dlp",
			"--write-auto-subs",    // Only auto-generated to be safe
			"--sub-lang", "hi",     // Hindi fallback
			"--sub-format", "vtt",
			"--skip-download",
			"--output", tmpDir+"/%(title)s.%(ext)s",
			url)

		output, err = cmd.CombinedOutput()
		if err != nil {
			logger.Errorf("yt-dlp fallback command also failed: %v", err)
			logger.Debugf("yt-dlp fallback output: %s", string(output))

			if ctx.Err() == context.DeadlineExceeded {
				return "", types.NewExtractorError(types.ErrorTimeout, "Request timeout on retry", err)
			}

			return "", types.NewExtractorError(types.ErrorNoSubtitles, "No subtitles available for this video", err)
		}
		logger.Info("Fallback succeeded with Hindi subtitles")
	}

	// Find the VTT file that was created
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		return "", types.NewExtractorError(types.ErrorGeneral, "Failed to read temp directory", err)
	}

	var vttFile string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".vtt") {
			vttFile = tmpDir + "/" + file.Name()
			logger.Debugf("Found VTT file: %s", file.Name())
			break
		}
	}

	if vttFile == "" {
		return "", types.NewExtractorError(types.ErrorNoSubtitles, "No subtitle file found - video may not have captions available", nil)
	}

	// Read and parse the VTT file
	vttContent, err := os.ReadFile(vttFile)
	if err != nil {
		return "", types.NewExtractorError(types.ErrorGeneral, "Failed to read VTT file", err)
	}

	// Parse VTT content to extract just the text
	transcript := parseVTTContent(string(vttContent))

	if len(transcript) == 0 {
		return "", types.NewExtractorError(types.ErrorNoSubtitles, "Extracted transcript is empty", nil)
	}

	// Point 4: Apply resource limits to prevent memory exhaustion
	if len(transcript) > config.MaxTranscriptLength {
		logger.Warnf("Transcript too long (%d chars), truncating to %d chars", len(transcript), config.MaxTranscriptLength)
		transcript = transcript[:config.MaxTranscriptLength] + "\n[TRUNCATED - Transcript was too long]"
	}

	logger.Infof("Successfully extracted transcript: %d characters", len(transcript))
	return transcript, nil
}

// parseVTTContent extracts text content from VTT subtitle format.
// YouTube auto-generated VTT uses overlapping cue blocks where each block
// repeats previous lines for the scrolling caption effect. We deduplicate
// by tracking the last seen line and only appending genuinely new content.
func parseVTTContent(vttContent string) string {
	lines := strings.Split(vttContent, "\n")
	var transcript strings.Builder

	htmlTagRe := regexp.MustCompile(`<[^>]*>`)
	numRe := regexp.MustCompile(`^\d+$`)

	seen := make(map[string]bool)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines, VTT header, and timestamp lines
		if line == "" ||
			strings.HasPrefix(line, "WEBVTT") ||
			strings.Contains(line, "-->") ||
			strings.HasPrefix(line, "NOTE") {
			continue
		}

		// Skip lines that look like cue identifiers (just numbers)
		if numRe.MatchString(line) {
			continue
		}

		// Clean up HTML tags and special characters
		line = htmlTagRe.ReplaceAllString(line, "")
		line = strings.ReplaceAll(line, "&lt;", "<")
		line = strings.ReplaceAll(line, "&gt;", ">")
		line = strings.ReplaceAll(line, "&amp;", "&")

		if len(line) > 0 && !seen[line] {
			seen[line] = true
			transcript.WriteString(line + " ")
		}
	}

	return strings.TrimSpace(transcript.String())
}