package main

import (
	"math/rand"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"youtube-transcript-mcp/internal/config"
	"youtube-transcript-mcp/internal/handlers"
	"youtube-transcript-mcp/internal/logger"
)

func main() {
	// Initialize logging system (Point 9)
	logger.Initialize()
	logger.Info("Starting YouTube Transcript MCP Server")

	// Seed random number generator for rate limiting
	rand.Seed(time.Now().UnixNano())

	// Create a new MCP server with tools enabled
	s := server.NewMCPServer(
		config.ServerName,
		config.ServerVersion,
	)

	// Create the transcript fetching tool
	transcriptTool := mcp.NewTool("get_transcript",
		mcp.WithDescription("Fetch transcript from a YouTube video URL using yt-dlp with enhanced error handling and security"),
		mcp.WithString("url",
			mcp.Required(),
			mcp.Description("YouTube video URL (e.g., https://youtube.com/watch?v=... or https://youtu.be/...)"),
		),
	)

	// Create the video info tool
	videoInfoTool := mcp.NewTool("get_video_info",
		mcp.WithDescription("Get metadata (title, channel, duration) from a YouTube video URL with graceful degradation"),
		mcp.WithString("url",
			mcp.Required(),
			mcp.Description("YouTube video URL (e.g., https://youtube.com/watch?v=... or https://youtu.be/...)"),
		),
	)

	// Add tool handlers using the new handler functions
	s.AddTool(transcriptTool, handlers.HandleGetTranscript)
	s.AddTool(videoInfoTool, handlers.HandleGetVideoInfo)

	logger.Info("MCP Server initialized with enhanced security and error handling")
	logger.Info("Available tools: get_transcript, get_video_info")

	// Start the server using stdio
	if err := server.ServeStdio(s); err != nil {
		logger.Errorf("Server error: %v", err)
	}
}