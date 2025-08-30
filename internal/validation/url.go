package validation

import (
	"net/url"
	"strings"

	"youtube-transcript-mcp/internal/config"
	"youtube-transcript-mcp/pkg/types"
)

// ValidateYouTubeURL validates if the URL is a secure, valid YouTube URL (Point 1)
// This prevents command injection and ensures only YouTube URLs are processed
func ValidateYouTubeURL(urlStr string) error {
	if urlStr == "" {
		return types.NewExtractorError(types.ErrorInvalidURL, "URL cannot be empty", nil)
	}

	// Parse the URL
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return types.NewExtractorError(types.ErrorInvalidURL, "Invalid URL format", err)
	}

	// Check scheme - only allow HTTP/HTTPS
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return types.NewExtractorError(types.ErrorInvalidURL, "Only HTTP/HTTPS URLs are allowed", nil)
	}

	// Prefer HTTPS for security
	if parsed.Scheme == "http" {
		// Convert to HTTPS
		parsed.Scheme = "https"
	}

	// Check host against whitelist
	if !config.ValidYouTubeHosts[parsed.Host] {
		return types.NewExtractorError(types.ErrorInvalidURL, "Not a valid YouTube domain", nil)
	}

	// Additional validation based on host
	if err := validateHostSpecificRules(parsed); err != nil {
		return err
	}

	return nil
}

// validateHostSpecificRules applies host-specific validation rules
func validateHostSpecificRules(parsed *url.URL) error {
	switch parsed.Host {
	case "youtu.be":
		// youtu.be URLs should have a video ID in the path
		if len(parsed.Path) <= 1 {
			return types.NewExtractorError(types.ErrorInvalidURL, "youtu.be URL missing video ID", nil)
		}
		// Remove leading slash and check if we have a valid-looking video ID
		videoID := strings.TrimPrefix(parsed.Path, "/")
		if len(videoID) < 10 || len(videoID) > 12 {
			return types.NewExtractorError(types.ErrorInvalidURL, "Invalid video ID format", nil)
		}

	case "youtube.com", "www.youtube.com", "m.youtube.com":
		// YouTube main domain URLs should either have /watch path with v parameter
		// or be other valid YouTube paths
		if strings.Contains(parsed.Path, config.YouTubeWatchPath) {
			videoID := parsed.Query().Get(config.YouTubeVideoParam)
			if videoID == "" {
				return types.NewExtractorError(types.ErrorInvalidURL, "YouTube watch URL missing video ID", nil)
			}
			// Basic video ID format validation
			if len(videoID) < 10 || len(videoID) > 12 {
				return types.NewExtractorError(types.ErrorInvalidURL, "Invalid video ID format", nil)
			}
		} else {
			// Allow other YouTube paths but they should start with /
			if !strings.HasPrefix(parsed.Path, "/") || len(parsed.Path) < 2 {
				return types.NewExtractorError(types.ErrorInvalidURL, "Invalid YouTube URL path", nil)
			}
		}
	}

	return nil
}

// IsYouTubeURL is a simple boolean check (for backward compatibility)
func IsYouTubeURL(urlStr string) bool {
	return ValidateYouTubeURL(urlStr) == nil
}