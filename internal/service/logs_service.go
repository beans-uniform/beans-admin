package service

import (
	"context"

	"beans/admin/internal/dao"
	"beans/admin/internal/errcode"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
)

type OperationLogsService interface {
	GetOperationLogs(ctx context.Context, req *request.GetOperationLogsRequest) (*response.OperationLogListResponse, errcode.ErrorCode)
}

type operationLogsService struct {
}

func NewOperationLogsService() OperationLogsService {
	return &operationLogsService{}
}

func (s *operationLogsService) GetOperationLogs(ctx context.Context, req *request.GetOperationLogsRequest) (*response.OperationLogListResponse, errcode.ErrorCode) {
	total, operationLogs, err := dao.GetOperationLogs(dao.Db.GetDB(), req.Page, req.PageSize, req.Method, req.Path, req.StatusCode)

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}
	return &response.OperationLogListResponse{
		BasePageResponse: response.BasePageResponse{
			Total:    int(total),
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Items: ConvertOperationLogModelToResponseList(operationLogs),
	}, errcode.OK
}
