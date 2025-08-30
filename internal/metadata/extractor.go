package metadata

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/anaskhan96/soup"

	"youtube-transcript-mcp/internal/logger"
	"youtube-transcript-mcp/internal/validation"
	"youtube-transcript-mcp/pkg/types"
)

// ExtractVideoInfo extracts metadata from YouTube URL with graceful degradation (Point 8)
func ExtractVideoInfo(url string) (*types.VideoInfo, error) {
	// Validate URL
	if err := validation.ValidateYouTubeURL(url); err != nil {
		return nil, err
	}

	logger.Infof("Extracting video metadata from URL: %s", url)

	// Fetch the video page
	resp, err := soup.Get(url)
	if err != nil {
		return nil, types.NewExtractorError(types.ErrorNetworkIssue, "Failed to fetch video page", err)
	}

	doc := soup.HTMLParse(resp)

	info := &types.VideoInfo{
		URL: url,
	}

	// Extract title with fallback (Point 8: Graceful degradation)
	info.Title = extractTitleWithFallback(doc)

	// Extract channel name with fallback (Point 8: Graceful degradation)
	info.Channel = extractChannelWithFallback(doc)

	// Extract duration with fallback (Point 8: Graceful degradation)
	info.Duration = extractDurationWithFallback(doc)

	logger.Infof("Successfully extracted video info: Title='%s', Channel='%s', Duration='%s'", 
		info.Title, info.Channel, info.Duration)

	return info, nil
}

// extractTitleWithFallback tries multiple methods to extract video title
func extractTitleWithFallback(doc soup.Root) string {
	// Method 1: Try meta property="og:title"
	if titleMeta := doc.Find("meta", "property", "og:title"); titleMeta.Error == nil {
		if title := titleMeta.Attrs()["content"]; title != "" {
			logger.Debugf("Found title via og:title meta tag: %s", title)
			return title
		}
	}

	// Method 2: Try <title> tag
	if titleTag := doc.Find("title"); titleTag.Error == nil {
		title := strings.TrimSuffix(titleTag.Text(), " - YouTube")
		if title != "" && title != "YouTube" {
			logger.Debugf("Found title via title tag: %s", title)
			return title
		}
	}

	// Method 3: Try to find title in JSON-LD structured data
	scripts := doc.FindAll("script")
	for _, script := range scripts {
		if strings.Contains(script.Attrs()["type"], "application/ld+json") {
			if title := extractFromJSONLD(script.Text(), "name"); title != "" {
				logger.Debugf("Found title via JSON-LD: %s", title)
				return title
			}
		}
	}

	// Method 4: Try to find in page scripts
	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, `"title":`) {
			regex := regexp.MustCompile(`"title"\s*:\s*"([^"]+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				logger.Debugf("Found title via script parsing: %s", match[1])
				return match[1]
			}
		}
	}

	// Graceful degradation: return placeholder instead of failing
	logger.Warn("Could not extract video title, using placeholder")
	return "Unknown Title"
}

// extractChannelWithFallback tries multiple methods to extract channel name
func extractChannelWithFallback(doc soup.Root) string {
	scripts := doc.FindAll("script")

	// Method 1: Look for channelName in script content
	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, `"channelName"`) {
			regex := regexp.MustCompile(`"channelName"\s*:\s*"([^"]+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				logger.Debugf("Found channel via channelName: %s", match[1])
				return match[1]
			}
		}
	}

	// Method 2: Alternative pattern for channel name
	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, `"author":`) {
			regex := regexp.MustCompile(`"author"\s*:\s*"([^"]+)"`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				logger.Debugf("Found channel via author: %s", match[1])
				return match[1]
			}
		}
	}

	// Method 3: Try meta tag approach
	if channelMeta := doc.Find("meta", "name", "author"); channelMeta.Error == nil {
		if channel := channelMeta.Attrs()["content"]; channel != "" {
			logger.Debugf("Found channel via meta author: %s", channel)
			return channel
		}
	}

	// Method 4: Try link tag for channel
	if channelLink := doc.Find("link", "itemprop", "url"); channelLink.Error == nil {
		href := channelLink.Attrs()["href"]
		if strings.Contains(href, "/channel/") || strings.Contains(href, "/c/") {
			// Extract channel name from URL if possible
			parts := strings.Split(href, "/")
			if len(parts) > 2 {
				channelName := parts[len(parts)-1]
				if channelName != "" {
					logger.Debugf("Found channel via link href: %s", channelName)
					return channelName
				}
			}
		}
	}

	// Graceful degradation: return placeholder instead of failing
	logger.Warn("Could not extract channel name, using placeholder")
	return "Unknown Channel"
}

// extractDurationWithFallback tries multiple methods to extract video duration
func extractDurationWithFallback(doc soup.Root) string {
	scripts := doc.FindAll("script")

	// Method 1: Look for lengthSeconds in script content
	for _, script := range scripts {
		scriptContent := script.Text()
		if strings.Contains(scriptContent, `"lengthSeconds"`) {
			regex := regexp.MustCompile(`"lengthSeconds"\s*:\s*"?(\d+)"?`)
			if match := regex.FindStringSubmatch(scriptContent); len(match) > 1 {
				duration := formatDuration(match[1])
				logger.Debugf("Found duration via lengthSeconds: %s", duration)
				return duration
			}
		}
	}

	// Method 2: Try to find duration in meta tags
	if durationMeta := doc.Find("meta", "itemprop", "duration"); durationMeta.Error == nil {
		if duration := durationMeta.Attrs()["content"]; duration != "" {
			// Convert ISO 8601 duration format if needed
			if formatted := parseISO8601Duration(duration); formatted != "" {
				logger.Debugf("Found duration via meta itemprop: %s", formatted)
				return formatted
			}
		}
	}

	// Method 3: Try JSON-LD structured data
	for _, script := range scripts {
		if strings.Contains(script.Attrs()["type"], "application/ld+json") {
			if duration := extractFromJSONLD(script.Text(), "duration"); duration != "" {
				if formatted := parseISO8601Duration(duration); formatted != "" {
					logger.Debugf("Found duration via JSON-LD: %s", formatted)
					return formatted
				}
			}
		}
	}

	// Graceful degradation: return placeholder instead of failing
	logger.Warn("Could not extract video duration, using placeholder")
	return "Unknown Duration"
}

// formatDuration converts seconds to readable format (improved version)
func formatDuration(secondsStr string) string {
	seconds, err := strconv.Atoi(secondsStr)
	if err != nil {
		logger.Debugf("Failed to parse duration: %s", secondsStr)
		return secondsStr + "s" // fallback to current behavior
	}

	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	} else if seconds < 3600 {
		return fmt.Sprintf("%dm%ds", seconds/60, seconds%60)
	}
	return fmt.Sprintf("%dh%dm%ds", seconds/3600, (seconds%3600)/60, seconds%60)
}

// parseISO8601Duration parses ISO 8601 duration format (PT1H2M3S)
func parseISO8601Duration(duration string) string {
	if !strings.HasPrefix(duration, "PT") {
		return ""
	}

	duration = strings.TrimPrefix(duration, "PT")
	
	// Extract hours, minutes, seconds using regex
	regex := regexp.MustCompile(`(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?`)
	matches := regex.FindStringSubmatch(duration)
	
	if len(matches) < 4 {
		return ""
	}

	var totalSeconds int
	
	// Hours
	if matches[1] != "" {
		if h, err := strconv.Atoi(matches[1]); err == nil {
			totalSeconds += h * 3600
		}
	}
	
	// Minutes
	if matches[2] != "" {
		if m, err := strconv.Atoi(matches[2]); err == nil {
			totalSeconds += m * 60
		}
	}
	
	// Seconds
	if matches[3] != "" {
		if s, err := strconv.Atoi(matches[3]); err == nil {
			totalSeconds += s
		}
	}

	return formatDuration(strconv.Itoa(totalSeconds))
}

// extractFromJSONLD extracts a field from JSON-LD structured data
func extractFromJSONLD(jsonContent, field string) string {
	// Simple regex-based extraction (could be improved with proper JSON parsing)
	regex := regexp.MustCompile(fmt.Sprintf(`"%s"\s*:\s*"([^"]+)"`, field))
	if match := regex.FindStringSubmatch(jsonContent); len(match) > 1 {
		return match[1]
	}
	return ""
}