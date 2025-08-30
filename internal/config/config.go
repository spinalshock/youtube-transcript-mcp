package config

import "time"

// Resource limits and timeouts (Point 4)
const (
	// Maximum transcript length to prevent memory exhaustion
	MaxTranscriptLength = 1024 * 1024 // 1MB

	// Maximum execution time for yt-dlp operations
	MaxExecutionTime = 45 * time.Second

	// Rate limiting configuration
	MinRateLimitMs = 1500 // 1.5 seconds
	MaxRateLimitMs = 3000 // 3 seconds

	// Temporary directory permissions
	TempDirPermissions = 0700

	// YouTube video URL patterns
	YouTubeWatchPath = "/watch"
	YouTubeVideoParam = "v"
)

// Valid YouTube hosts
var ValidYouTubeHosts = map[string]bool{
	"youtube.com":     true,
	"www.youtube.com": true,
	"youtu.be":        true,
	"m.youtube.com":   true,
}

// Language priorities for subtitle extraction
var LanguagePriorities = []string{"en", "en-US", "hi", "es", "fr", "de"}

// Server configuration
const (
	ServerName    = "youtube-transcript-mcp"
	ServerVersion = "1.0.0"
)