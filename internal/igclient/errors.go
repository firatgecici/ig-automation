package igclient

import (
	"encoding/json"
	"fmt"
)

// APIError represents Meta's Graph API error envelope:
// {"error": {"message","type","code","error_subcode","fbtrace_id"}}
// RawBody is kept so callers (reply_log.error_detail) can persist the full
// response for later debugging even if the envelope doesn't parse as expected.
type APIError struct {
	StatusCode   int
	Message      string
	Type         string
	Code         int
	ErrorSubcode int
	FBTraceID    string
	RawBody      string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("igclient: %s (type=%s code=%d subcode=%d status=%d)", e.Message, e.Type, e.Code, e.ErrorSubcode, e.StatusCode)
	}
	return fmt.Sprintf("igclient: request failed with status %d: %s", e.StatusCode, e.RawBody)
}

func newAPIError(statusCode int, body []byte) error {
	e := &APIError{StatusCode: statusCode, RawBody: string(body)}

	var envelope struct {
		Error struct {
			Message      string `json:"message"`
			Type         string `json:"type"`
			Code         int    `json:"code"`
			ErrorSubcode int    `json:"error_subcode"`
			FBTraceID    string `json:"fbtrace_id"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Error.Message != "" {
		e.Message = envelope.Error.Message
		e.Type = envelope.Error.Type
		e.Code = envelope.Error.Code
		e.ErrorSubcode = envelope.Error.ErrorSubcode
		e.FBTraceID = envelope.Error.FBTraceID
	}
	return e
}
