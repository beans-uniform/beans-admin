package service

import (
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/response"
)

// #region User
func ConvertUserModelToResponse(user *model_core.User, roleIDs []int) *response.UserInfoResponse {
	rv := &response.UserInfoResponse{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Email:     user.Email,
		Phone:     user.Phone,
		Status:    int(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	if len(roleIDs) > 0 {
		rv.RoleIDs = roleIDs
	}
	return rv
}

func ConvertUserModelToResponseList(userModels []*model_core.User) []*response.UserInfoResponse {
	responseList := make([]*response.UserInfoResponse, 0, len(userModels))
	for _, userModel := range userModels {
		responseList = append(responseList, ConvertUserModelToResponse(userModel, nil))
	}
	return responseList
}

func HasSystemOrRootRole(roleModels []*model_core.CoreRole) bool {
	for _, roleModel := range roleModels {
		if roleModel.IsSystem || roleModel.ParentID == 0 {
			return true
		}
	}
	return false
}

//#endregion User

// #region Api
func ConvertApiModelToResponse(api *model_core.CoreApis) *response.ApiInfoResponse {
	return &response.ApiInfoResponse{
		ID:          int(api.ID),
		Name:        api.Name,
		Path:        api.Path,
		Method:      api.Method,
		Group:       api.ApiGroup,
		Status:      int(api.Status),
		Description: api.Description,
		CreatedAt:   api.CreatedAt,
		UpdatedAt:   api.UpdatedAt,
	}
}

func ConvertApiModelToResponseList(apiModels []*model_core.CoreApis) []*response.ApiInfoResponse {
	responseList := make([]*response.ApiInfoResponse, 0, len(apiModels))
	for _, apiModel := range apiModels {
		responseList = append(responseList, ConvertApiModelToResponse(apiModel))
	}
	return responseList
}

// #region Operation Logs
func ConvertOperationLogModelToResponse(operationLog *model_core.CoreOperationLogs) *response.OperationLogInfoResponse {
	return &response.OperationLogInfoResponse{
		ID:           operationLog.ID,
		UserID:       operationLog.UserID,
		Username:     operationLog.Username,
		Method:       operationLog.Method,
		Path:         operationLog.Path,
		IP:           operationLog.IP,
		UserAgent:    operationLog.UserAgent,
		RequestBody:  operationLog.RequestBody,
		ResponseBody: operationLog.ResponseBody,
		StatusCode:   operationLog.StatusCode,
		ErrorMessage: operationLog.ErrorMessage,
		LatencyMs:    operationLog.LatencyMs,
		CreatedAt:    operationLog.CreatedAt,
	}
}

func ConvertOperationLogModelToResponseList(operationLogs []*model_core.CoreOperationLogs) []*response.OperationLogInfoResponse {
	responseList := make([]*response.OperationLogInfoResponse, 0, len(operationLogs))
	for _, operationLog := range operationLogs {
		responseList = append(responseList, ConvertOperationLogModelToResponse(operationLog))
	}
	return responseList
}

//#endregion Operation Logs
