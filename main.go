package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/anaskhan96/soup"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// VideoInfo holds metadata about a YouTube video
type VideoInfo struct {
	Title    string `json:"title"`
	Channel  string `json:"channel"`
	Duration string `json:"duration"`
	URL      string `json:"url"`
}

func randomSleep(minMs, maxMs int) {
	if minMs >= maxMs {
		maxMs = minMs + 1
	}
	duration := minMs + rand.Intn(maxMs-minMs)
	log.Printf("Sleeping for %d ms to avoid rate limits...", duration)
	time.Sleep(time.Duration(duration) * time.Millisecond)
}

// getTranscript fetches transcript from YouTube URL using yt-dlp
func getTranscript(url string) (string, error) {
	// Validate URL is a YouTube URL
	if !isYouTubeURL(url) {
		return "", fmt.Errorf("invalid URL: not a YouTube video URL")
	}
	
	// Random sleep before each fetch
	randomSleep(1500, 3000) // 1.5–3 seconds

	log.Printf("Fetching transcript using yt-dlp for URL: %s", url)
	
	// Create a temporary directory for yt-dlp output
	tmpDir, err := os.MkdirTemp("", "yt-transcript-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)
	
	// Try to get subtitles with yt-dlp
	// Prioritize English, but accept first available language to avoid rate limits
	cmd := exec.Command("yt-dlp", 
		// "--cookies", "./cookies.txt",
		"--write-subs",         // Try manual subtitles first
		"--write-auto-subs",    // Fallback to auto-generated
		"--sub-lang", "en",     // Start with English only to avoid rate limits
		"--sub-format", "vtt",  // VTT format is easier to parse
		"--skip-download",      // Don't download video
		"--output", tmpDir+"/%(title)s.%(ext)s",
		url)
	
	// Capture stderr to see error details
	cmd.Stdin = nil
	
	log.Printf("Running yt-dlp command: %s", cmd.String())
	
	// Capture both stdout and stderr for debugging
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("yt-dlp command failed for English: %v", err)
		log.Printf("yt-dlp output: %s", string(output))
		
		// Try with any available language as fallback
		log.Printf("Retrying with any available language...")

		// Random sleep before each fetch
		randomSleep(2500, 4000) // 2.5–4 seconds

		cmd = exec.Command("yt-dlp", 
			"--write-auto-subs",    // Only auto-generated to be safe
			"--sub-lang", "hi",       // grab whatever is available
			"--sub-format", "vtt",
			"--skip-download",
			"--output", tmpDir+"/%(title)s.%(ext)s",
			url)
		
		output, err = cmd.CombinedOutput()
		if err != nil {
			log.Printf("yt-dlp fallback command also failed: %v", err)
			log.Printf("yt-dlp fallback output: %s", string(output))
			return "", fmt.Errorf("yt-dlp failed to extract subtitles: %v", err)
		}
		log.Printf("Fallback succeeded, proceeding with any available subtitle")
	}
	
	// Find the VTT file that was created
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		return "", fmt.Errorf("failed to read temp directory: %v", err)
	}
	
	var vttFile string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".vtt") {
			vttFile = tmpDir + "/" + file.Name()
			log.Printf("Found VTT file: %s", file.Name())
			break
		}
	}
	
	if vttFile == "" {
		return "", fmt.Errorf("no subtitle file found - video may not have captions available")
	}
	
	// Read and parse the VTT file
	vttContent, err := os.ReadFile(vttFile)
	if err != nil {
		return "", fmt.Errorf("failed to read VTT file: %v", err)
	}
	
	// Parse VTT content to extract just the text
	transcript := parseVTTContent(string(vttContent))
	
	if len(transcript) == 0 {
		return "", fmt.Errorf("extracted transcript is empty")
	}
	
	log.Printf("Successfully extracted transcript with yt-dlp: %d characters", len(transcript))
	return transcript, nil
}

// parseVTTContent extracts text content from VTT subtitle format
func parseVTTContent(vttContent string) string {
	lines := strings.Split(vttContent, "\n")
	var transcript strings.Builder
	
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
		if matched, _ := regexp.MatchString(`^\d+$`, line); matched {
			continue
		}
		
		// Clean up HTML tags and special characters
		line = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(line, "")
		line = strings.ReplaceAll(line, "&lt;", "<")
		line = strings.ReplaceAll(line, "&gt;", ">")
		line = strings.ReplaceAll(line, "&amp;", "&")
		
		if len(line) > 0 {
			transcript.WriteString(line + " ")
		}
	}
	
	return strings.TrimSpace(transcript.String())
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// isYouTubeURL validates if the URL is a valid YouTube URL
func isYouTubeURL(url string) bool {
	return strings.Contains(url, "youtube.com/watch") || strings.Contains(url, "youtu.be/")
}

// getVideoInfo extracts metadata from YouTube URL
func getVideoInfo(url string) (*VideoInfo, error) {
	// Validate URL is a YouTube URL
	if !isYouTubeURL(url) {
		return nil, fmt.Errorf("invalid URL: not a YouTube video URL")
	}
	// Fetch the video page
	resp, err := soup.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video page: %v", err)
	}

	doc := soup.HTMLParse(resp)
	
	info := &VideoInfo{
		URL: url,
	}

	// Extract title from meta property="og:title" or <title> tag
	if titleMeta := doc.Find("meta", "property", "og:title"); titleMeta.Error == nil {
		info.Title = titleMeta.Attrs()["content"]
	} else if titleTag := doc.Find("title"); titleTag.Error == nil {
		info.Title = strings.TrimSuffix(titleTag.Text(), " - YouTube")
	}

	// Extract channel name from meta property="og:url" or channelName
	scripts := doc.FindAll("script")
	for _, script := range scripts {
		scriptContent := script.Text()
		
		// Look for channel name in various script patterns
		if strings.Contains(scriptContent, `"channelName"`) {
			regex := regexp.MustCompile(`"channelName":"([^"]+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				info.Channel = match[1]
				break
			}
		}
		
		// Alternative pattern for channel name
		if strings.Contains(scriptContent, `"author":"`) {
			regex := regexp.MustCompile(`"author":"([^"]+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				info.Channel = match[1]
				break
			}
		}
	}

	// Extract duration from script content
	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, `"lengthSeconds"`) {
			regex := regexp.MustCompile(`"lengthSeconds":"(\d+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				if seconds := match[1]; seconds != "" {
					info.Duration = formatDuration(seconds)
				}
				break
			}
		}
	}

	// Validate we got the essential info
	if info.Title == "" {
		return nil, fmt.Errorf("could not extract video title")
	}

	return info, nil
}

// formatDuration converts seconds to MM:SS or HH:MM:SS format
func formatDuration(secondsStr string) string {
	// Simple implementation - convert string to approximate duration format
	// This is a fallback since we're parsing from seconds string
	if len(secondsStr) >= 3 {
		return secondsStr + "s" // Return as seconds for now
	}
	return secondsStr + "s"
}

func main() {
	// Create a new MCP server with tools enabled
	s := server.NewMCPServer(
		"youtube-transcript-mcp",
		"1.0.0",
	)

	// Create the transcript fetching tool
	transcriptTool := mcp.NewTool("get_transcript",
		mcp.WithDescription("Fetch transcript from a YouTube video URL"),
		mcp.WithString("url",
			mcp.Required(),
			mcp.Description("YouTube video URL (e.g., https://youtube.com/watch?v=... or https://youtu.be/...)"),
		),
	)

	// Create the video info tool
	videoInfoTool := mcp.NewTool("get_video_info",
		mcp.WithDescription("Get metadata (title, channel, duration) from a YouTube video URL"),
		mcp.WithString("url",
			mcp.Required(),
			mcp.Description("YouTube video URL (e.g., https://youtube.com/watch?v=... or https://youtu.be/...)"),
		),
	)

	// Add transcript tool handler
	s.AddTool(transcriptTool, handleGetTranscript)
	
	// Add video info tool handler
	s.AddTool(videoInfoTool, handleGetVideoInfo)

	// Start the server using stdio
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func handleGetTranscript(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	url, ok := arguments["url"].(string)
	if !ok || url == "" {
		return mcp.NewToolResultError("Missing or invalid 'url' parameter"), nil
	}

	transcript, err := getTranscript(url)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch transcript: %s", err.Error())), nil
	}

	return mcp.NewToolResultText(transcript), nil
}

func handleGetVideoInfo(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	url, ok := arguments["url"].(string)
	if !ok || url == "" {
		return mcp.NewToolResultError("Missing or invalid 'url' parameter"), nil
	}

	info, err := getVideoInfo(url)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get video info: %s", err.Error())), nil
	}

	// Return as JSON
	jsonData, err := json.Marshal(info)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize video info: %s", err.Error())), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

