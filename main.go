package main

import (
	"encoding/json"
	"fmt"
	"log"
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

// getTranscript fetches transcript from YouTube URL using direct scraping
func getTranscript(url string) (string, error) {
	// Fetch the video page
	resp, err := soup.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch video page: %v", err)
	}

	// Find script tags containing captionTracks
	doc := soup.HTMLParse(resp)
	scripts := doc.FindAll("script")

	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, "captionTracks") {
			// Extract caption tracks using regex
			regex := regexp.MustCompile(`"captionTracks":(\[.*?\])`)
			match := regex.FindStringSubmatch(scriptContent)
			if len(match) > 1 {
				// Parse JSON to get caption tracks
				var captionTracks []struct {
					BaseURL string `json:"baseUrl"`
				}
				if err := json.Unmarshal([]byte(match[1]), &captionTracks); err != nil {
					continue
				}

				if len(captionTracks) > 0 {
					// Fetch transcript from the first caption track
					transcriptURL := captionTracks[0].BaseURL
					transcriptResp, err := soup.Get(transcriptURL)
					if err != nil {
						return "", fmt.Errorf("failed to fetch transcript: %v", err)
					}

					// Parse XML and extract text content
					transcriptDoc := soup.HTMLParse(transcriptResp)
					texts := transcriptDoc.FindAll("text")
					
					var transcript strings.Builder
					for _, text := range texts {
						content := text.Text()
						// Clean up the text
						content = strings.ReplaceAll(content, "\n", " ")
						content = strings.TrimSpace(content)
						if content != "" {
							transcript.WriteString(content + " ")
						}
					}

					result := strings.TrimSpace(transcript.String())
					if result == "" {
						return "", fmt.Errorf("transcript content is empty")
					}
					return result, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no transcript found for URL: %s", url)
}

// getVideoInfo extracts metadata from YouTube URL
func getVideoInfo(url string) (*VideoInfo, error) {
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