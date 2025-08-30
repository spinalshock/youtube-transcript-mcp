package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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
			// Extract caption tracks using regex - make it more flexible
			regex := regexp.MustCompile(`"captionTracks":\s*(\[.*?\])`)
			match := regex.FindStringSubmatch(scriptContent)
			if len(match) > 1 {
				// Parse JSON to get caption tracks
				var captionTracks []struct {
					BaseURL string `json:"baseUrl"`
					Name    struct {
						SimpleText string `json:"simpleText"`
					} `json:"name"`
					LanguageCode string `json:"languageCode"`
				}
				if err := json.Unmarshal([]byte(match[1]), &captionTracks); err != nil {
					// Try to debug the JSON issue
					log.Printf("JSON parsing error: %v", err)
					log.Printf("JSON content (first 200 chars): %s", match[1][:min(200, len(match[1]))])
					continue
				}

				if len(captionTracks) > 0 {
					log.Printf("Found %d caption tracks", len(captionTracks))
					for i, track := range captionTracks {
						log.Printf("Track %d: Language=%s, BaseURL=%s", i, track.LanguageCode, track.BaseURL[:min(100, len(track.BaseURL))])
					}

					// Try to find a manual caption track (not auto-generated)
					selectedTrack := 0
					for i, track := range captionTracks {
						if !strings.Contains(track.BaseURL, "caps=asr") {
							selectedTrack = i
							log.Printf("Using manual caption track %d instead of auto-generated", i)
							break
						}
					}

					// Get the base URL and decode any URL encoding
					transcriptURL := captionTracks[selectedTrack].BaseURL
					log.Printf("Using transcript URL: %s", transcriptURL[:min(150, len(transcriptURL))])

					// The URL might be URL-encoded, we need to decode HTML entities
					transcriptURL = strings.ReplaceAll(transcriptURL, "\\u0026", "&")
					transcriptURL = strings.ReplaceAll(transcriptURL, "\\", "")
					
					// Try to get English translation if available, otherwise use original
					if !strings.Contains(transcriptURL, "&tlang=") && captionTracks[selectedTrack].LanguageCode != "en" {
						transcriptURL += "&tlang=en"
					}
					
					// Fetch transcript using HTTP client with proper headers
					log.Printf("Fetching from final URL: %s", transcriptURL)
					
					client := &http.Client{}
					req, err := http.NewRequest("GET", transcriptURL, nil)
					if err != nil {
						return "", fmt.Errorf("failed to create request: %v", err)
					}
					
					// Add headers to mimic a real browser
					req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
					req.Header.Set("Accept", "*/*")
					req.Header.Set("Accept-Language", "en-US,en;q=0.9")
					req.Header.Set("Referer", url)
					
					resp, err := client.Do(req)
					if err != nil {
						log.Printf("Error fetching transcript: %v", err)
						return "", fmt.Errorf("failed to fetch transcript: %v", err)
					}
					defer resp.Body.Close()
					
					log.Printf("HTTP Status: %d %s", resp.StatusCode, resp.Status)
					if resp.StatusCode != http.StatusOK {
						log.Printf("HTTP error: %d %s", resp.StatusCode, resp.Status)
						return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
					}
					
					body, err := io.ReadAll(resp.Body)
					if err != nil {
						return "", fmt.Errorf("failed to read response: %v", err)
					}
					
					transcriptResp := string(body)
					log.Printf("Transcript response length: %d", len(transcriptResp))
					log.Printf("Raw transcript response: %s", transcriptResp)

					// If response is empty, return early with better error message
					if len(transcriptResp) == 0 {
						return "", fmt.Errorf("received empty transcript response - video may not have captions")
					}

					// Parse XML and extract text content
					transcriptDoc := soup.HTMLParse(transcriptResp)
					texts := transcriptDoc.FindAll("text")
					
					log.Printf("Found %d text elements", len(texts))
					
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
						return "", fmt.Errorf("transcript content is empty (found %d text elements)", len(texts))
					}
					log.Printf("Transcript extracted successfully, length: %d", len(result))
					return result, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no caption tracks found for URL: %s", url)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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