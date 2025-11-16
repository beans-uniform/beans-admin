package service

import (
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/response"
)

func (s *roleService) convertRoleModelToResponse(roleModel *model_core.CoreRole) *response.RoleInfoResponse {
	return &response.RoleInfoResponse{
		ID:          int(roleModel.ID),
		Name:        roleModel.Name,
		DisplayName: roleModel.DisplayName,
		Description: roleModel.Description,
		ParentID:    roleModel.ParentID,
		Level:       roleModel.Level,
		Status:      int(roleModel.Status),
		IsSystem:    roleModel.IsSystem,
		CreatedAt:   roleModel.CreatedAt,
	}
}

func (s *roleService) convertRoleModelToResponseList(roleModels []*model_core.CoreRole) []*response.RoleInfoResponse {
	responseList := make([]*response.RoleInfoResponse, 0, len(roleModels))
	for _, roleModel := range roleModels {
		responseList = append(responseList, s.convertRoleModelToResponse(roleModel))
	}
	return responseList
}
