package handlers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"youtube-transcript-mcp/internal/logger"
	"youtube-transcript-mcp/internal/metadata"
	"youtube-transcript-mcp/internal/transcript"
	"youtube-transcript-mcp/pkg/types"
)

// HandleGetTranscript handles the get_transcript MCP tool call with better error messages (Point 5)
func HandleGetTranscript(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	url, ok := arguments["url"].(string)
	if !ok || url == "" {
		logger.Warn("get_transcript called with missing or invalid URL parameter")
		return mcp.NewToolResultError("Missing or invalid 'url' parameter"), nil
	}

	logger.Infof("Processing transcript request for URL: %s", url)

	transcriptText, err := transcript.ExtractTranscript(url)
	if err != nil {
		// Point 5: Provide structured error info for AI agents with helpful context
		errorMsg := buildUserFriendlyErrorMessage("transcript extraction", err)
		logger.Errorf("Transcript extraction failed: %v", err)
		return mcp.NewToolResultError(errorMsg), nil
	}

	logger.Infof("Successfully processed transcript request: %d characters extracted", len(transcriptText))
	return mcp.NewToolResultText(transcriptText), nil
}

// HandleGetVideoInfo handles the get_video_info MCP tool call with better error messages (Point 5)
func HandleGetVideoInfo(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	url, ok := arguments["url"].(string)
	if !ok || url == "" {
		logger.Warn("get_video_info called with missing or invalid URL parameter")
		return mcp.NewToolResultError("Missing or invalid 'url' parameter"), nil
	}

	logger.Infof("Processing video info request for URL: %s", url)

	info, err := metadata.ExtractVideoInfo(url)
	if err != nil {
		// Point 5: Provide structured error info for AI agents
		errorMsg := buildUserFriendlyErrorMessage("video info extraction", err)
		logger.Errorf("Video info extraction failed: %v", err)
		return mcp.NewToolResultError(errorMsg), nil
	}

	// Return as JSON
	jsonData, err := json.Marshal(info)
	if err != nil {
		logger.Errorf("Failed to serialize video info: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize video info: %s", err.Error())), nil
	}

	logger.Infof("Successfully processed video info request: Title='%s', Channel='%s'", info.Title, info.Channel)
	return mcp.NewToolResultText(string(jsonData)), nil
}

// buildUserFriendlyErrorMessage creates helpful error messages for AI agents (Point 5)
func buildUserFriendlyErrorMessage(operation string, err error) string {
	baseMsg := fmt.Sprintf("Failed to perform %s: %s", operation, err.Error())

	// If it's our custom error type, provide specific context
	if extractorErr, ok := err.(*types.ExtractorError); ok {
		switch extractorErr.Type {
		case types.ErrorInvalidURL:
			return baseMsg + " (Please provide a valid YouTube video URL like https://youtube.com/watch?v=... or https://youtu.be/...)"
		
		case types.ErrorRateLimit:
			return baseMsg + " (YouTube is rate limiting requests - please try again in a few minutes or use a different network)"
		
		case types.ErrorNoSubtitles:
			return baseMsg + " (This video does not have captions/subtitles available. Try a different video or check if captions are enabled)"
		
		case types.ErrorTimeout:
			return baseMsg + " (The operation timed out - this may be due to network issues or a very long video)"
		
		case types.ErrorNetworkIssue:
			return baseMsg + " (Network connectivity issue - check your internet connection and try again)"
		
		case types.ErrorGeneral:
			// For general errors, try to provide context based on error content
			errorText := strings.ToLower(err.Error())
			if strings.Contains(errorText, "temp") || strings.Contains(errorText, "directory") {
				return baseMsg + " (Temporary file system issue - try again)"
			}
			if strings.Contains(errorText, "permission") {
				return baseMsg + " (File permission issue - check system permissions)"
			}
			return baseMsg + " (An unexpected error occurred - please try again)"
		}
	}

	// For non-ExtractorError types, try to infer the issue
	errorText := strings.ToLower(err.Error())
	
	if strings.Contains(errorText, "rate limit") || strings.Contains(errorText, "429") {
		return baseMsg + " (YouTube rate limiting detected - try again in a few minutes)"
	}
	
	if strings.Contains(errorText, "timeout") || strings.Contains(errorText, "deadline") {
		return baseMsg + " (Request timeout - video may be too long or network issues)"
	}
	
	if strings.Contains(errorText, "network") || strings.Contains(errorText, "connection") {
		return baseMsg + " (Network connectivity issue - check internet connection)"
	}
	
	if strings.Contains(errorText, "not found") || strings.Contains(errorText, "404") {
		return baseMsg + " (Video not found - check if the URL is correct and the video is still available)"
	}
	
	if strings.Contains(errorText, "private") || strings.Contains(errorText, "unavailable") {
		return baseMsg + " (Video is private or unavailable - try a different public video)"
	}

	// Default case with general guidance
	return baseMsg + " (Try with a different YouTube video URL or check your network connection)"
}