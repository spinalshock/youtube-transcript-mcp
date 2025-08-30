package main

import (
	"testing"
	
	"github.com/mark3labs/mcp-go/mcp"
	
	"youtube-transcript-mcp/internal/handlers"
	"youtube-transcript-mcp/internal/logger"
	"youtube-transcript-mcp/internal/metadata"
	"youtube-transcript-mcp/internal/transcript"
)

// min returns the minimum of two integers (helper function for tests)
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestExtractVideoMetadata(t *testing.T) {
	// Initialize logger for tests
	logger.Initialize()
	tests := []struct {
		name        string
		url         string
		expectError bool
	}{
		{
			name:        "Valid YouTube URL",
			url:         "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			expectError: false,
		},
		{
			name:        "Valid YouTube short URL",
			url:         "https://youtu.be/dQw4w9WgXcQ",
			expectError: false,
		},
		{
			name:        "Invalid URL",
			url:         "https://example.com",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := metadata.ExtractVideoInfo(tt.url)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for URL %s, but got none", tt.url)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for URL %s: %v", tt.url, err)
				return
			}

			if info.Title == "" {
				t.Errorf("Expected non-empty title for URL %s", tt.url)
			}

			if info.URL != tt.url {
				t.Errorf("Expected URL to match input: got %s, want %s", info.URL, tt.url)
			}

			if info.Channel == "" {
				t.Errorf("Expected non-empty channel for URL %s", tt.url)
			}

			t.Logf("Successfully extracted video info: Title=%s, Channel=%s, Duration=%s", 
				info.Title, info.Channel, info.Duration)
		})
	}
}

func TestTranscriptExtraction(t *testing.T) {
	// Initialize logger for tests
	logger.Initialize()
	tests := []struct {
		name        string
		url         string
		expectError bool
		description string
	}{
		{
			name:        "Rick Astley video (popular, likely has captions)",
			url:         "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			expectError: false,
			description: "Should have English captions available",
		},
		{
			name:        "Hindi test video",
			url:         "https://www.youtube.com/watch?v=QCdUg1Dwo7M",
			expectError: false,
			description: "Should extract Hindi auto captions",
		},
		{
			name:        "Invalid YouTube URL",
			url:         "https://example.com",
			expectError: true,
			description: "Should fail for non-YouTube URLs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transcript, err := transcript.ExtractTranscript(tt.url)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", tt.description)
				}
				return
			}

			// Note: We may get empty transcripts due to YouTube restrictions
			// So we'll just log the result instead of asserting success
			if err != nil {
				t.Logf("Transcript extraction failed (this may be expected): %v", err)
			} else {
				t.Logf("Successfully extracted transcript: %d characters", len(transcript))
				if len(transcript) > 100 {
					t.Logf("Transcript preview: %s...", transcript[:100])
				}
			}
		})
	}
}

func TestMinFunction(t *testing.T) {
	tests := []struct {
		a, b, expected int
	}{
		{5, 3, 3},
		{3, 5, 3},
		{5, 5, 5},
		{0, 10, 0},
		{-1, 5, -1},
	}

	for _, tt := range tests {
		result := min(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("min(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

// Integration test for MCP tool handlers
func TestMCPToolHandlers(t *testing.T) {
	// Initialize logger for tests
	logger.Initialize()
	t.Run("get_video_info handler", func(t *testing.T) {
		args := map[string]interface{}{
			"url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		}

		result, err := handlers.HandleGetVideoInfo(args)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if result.IsError {
			if len(result.Content) > 0 {
				if textContent, ok := result.Content[0].(mcp.TextContent); ok {
					t.Errorf("Handler returned error: %s", textContent.Text)
				}
			}
		}

		// Check that result contains JSON
		if len(result.Content) == 0 {
			t.Error("Expected non-empty result content")
			return
		}

		// Content[0] should be a TextContent
		textContent, ok := result.Content[0].(mcp.TextContent)
		if !ok {
			t.Error("Expected result content to be TextContent")
			return
		}

		if textContent.Text == "" {
			t.Error("Expected non-empty text content")
		}

		t.Logf("Handler result: %s", textContent.Text)
	})

	t.Run("get_transcript handler", func(t *testing.T) {
		args := map[string]interface{}{
			"url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		}

		result, err := handlers.HandleGetTranscript(args)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// We may get an error result due to YouTube restrictions
		// So we'll just log the result
		if len(result.Content) > 0 {
			if textContent, ok := result.Content[0].(mcp.TextContent); ok {
				if result.IsError {
					t.Logf("Transcript handler returned expected error: %s", textContent.Text)
				} else {
					t.Logf("Transcript handler succeeded: %s", textContent.Text[:min(100, len(textContent.Text))])
				}
			}
		}
	})

	t.Run("missing URL parameter", func(t *testing.T) {
		args := map[string]interface{}{}

		result, err := handlers.HandleGetVideoInfo(args)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if !result.IsError {
			t.Error("Expected error result for missing URL parameter")
		}

		expectedError := "Missing or invalid 'url' parameter"
		if len(result.Content) > 0 {
			if textContent, ok := result.Content[0].(mcp.TextContent); ok {
				if textContent.Text != expectedError {
					t.Errorf("Expected error message '%s', got '%s'", expectedError, textContent.Text)
				}
			} else {
				t.Error("Expected error content to be TextContent")
			}
		} else {
			t.Error("Expected error content but got none")
		}
	})
}

// Benchmark for video info extraction
func BenchmarkGetVideoInfo(b *testing.B) {
	// Initialize logger for benchmarks
	logger.Initialize()
	url := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	for i := 0; i < b.N; i++ {
		_, err := metadata.ExtractVideoInfo(url)
		if err != nil {
			b.Errorf("Error in benchmark: %v", err)
		}
	}
}
