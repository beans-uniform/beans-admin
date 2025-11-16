package request

type GetOperationLogsRequest struct {
	BasePageRequest
	Method     string `json:"method" form:"method"`
	Path       string `json:"path" form:"path"`
	StatusCode *int   `json:"status_code" form:"status_code"`
}

func (r *GetOperationLogsRequest) Validate() error {
	if err := r.BasePageRequest.Validate(); err != nil {
		return err
	}
	return nil
}
