package types

// VideoInfo holds metadata about a YouTube video
type VideoInfo struct {
	Title    string `json:"title"`
	Channel  string `json:"channel"`
	Duration string `json:"duration"`
	URL      string `json:"url"`
}

// ErrorType represents different types of errors that can occur
type ErrorType int

const (
	ErrorInvalidURL ErrorType = iota
	ErrorRateLimit
	ErrorNoSubtitles
	ErrorTimeout
	ErrorNetworkIssue
	ErrorGeneral
)

// ExtractorError provides structured error information
type ExtractorError struct {
	Type    ErrorType
	Message string
	Cause   error
}

func (e *ExtractorError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

// NewExtractorError creates a new ExtractorError
func NewExtractorError(errorType ErrorType, message string, cause error) *ExtractorError {
	return &ExtractorError{
		Type:    errorType,
		Message: message,
		Cause:   cause,
	}
}