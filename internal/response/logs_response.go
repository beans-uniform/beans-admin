package response

import "time"

type OperationLogInfoResponse struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Username     string    `json:"username"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	IP           string    `json:"ip"`
	UserAgent    string    `json:"user_agent"`
	RequestBody  string    `json:"request_body"`
	ResponseBody string    `json:"response_body"`
	StatusCode   int       `json:"status_code"`
	ErrorMessage string    `json:"error_message"`
	LatencyMs    int       `json:"latency_ms"`
	CreatedAt    time.Time `json:"created_at"`
}

type OperationLogListResponse struct {
	BasePageResponse
	Items []*OperationLogInfoResponse `json:"items"`
}
