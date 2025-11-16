package service

import (
	"context"
	"errors"

	"beans/admin/global"
	"beans/admin/internal/dao"
	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/request"
	"beans/admin/internal/response"

	"gorm.io/gorm"
)

type ApiService interface {
	GetApiList(ctx context.Context, req *request.GetApiListRequest) (*response.ApiListResponse, errcode.ErrorCode)
	GetApiInfo(ctx context.Context, id int) (*response.ApiInfoResponse, errcode.ErrorCode)
	CreateApi(ctx context.Context, req *request.CreateApiRequest) (*response.ApiInfoResponse, errcode.ErrorCode)
	UpdateApi(ctx context.Context, id int, req *request.UpdateApiRequest) (*response.ApiInfoResponse, errcode.ErrorCode)
	DeleteApi(ctx context.Context, id int) errcode.ErrorCode
}

type apiService struct {
}

func NewApiService() ApiService {
	return &apiService{}
}

func (s *apiService) GetApiInfo(ctx context.Context, id int) (*response.ApiInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	apiModel, err := dao.GetApiWithID(dao.Db.GetDB(), id)
	if err != nil {
		log.Errorf("get api with id: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ApiNotFound
		}
		return nil, errcode.InternalServerErr.WithError(err)
	}
	if apiModel == nil {
		return nil, errcode.ApiNotFound
	}
	return ConvertApiModelToResponse(apiModel), errcode.OK
}

func (s *apiService) GetApiList(ctx context.Context, req *request.GetApiListRequest) (*response.ApiListResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	total, apiList, err := dao.GetApiList(dao.Db.GetDB(), req.Page, req.PageSize, req.Path, req.Method, req.Group)
	if err != nil {
		log.Errorf("get api list: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	return &response.ApiListResponse{
		BasePageResponse: response.BasePageResponse{
			Total:    int(total),
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Items: ConvertApiModelToResponseList(apiList),
	}, errcode.OK
}

func (s *apiService) CreateApi(ctx context.Context, req *request.CreateApiRequest) (*response.ApiInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var apiModel *model_core.CoreApis
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		// check api name or path is exist
		isExist, innerErr := dao.CheckApiNameOrPathIsExist(tx, req.Name, req.Path, nil)
		if innerErr != nil {
			log.Errorf("check api name or path is exist: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if isExist {
			return errcode.ApiNameOrPathAlreadyExists
		}

		// create api
		apiModel, innerErr = dao.CreateApi(tx, req.Name, req.Path, req.Method, req.Description, req.Group)
		if innerErr != nil {
			log.Errorf("create api: %v", err)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return ConvertApiModelToResponse(apiModel), errcode.OK
}

func (s *apiService) UpdateApi(ctx context.Context, id int, req *request.UpdateApiRequest) (*response.ApiInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var apiModel *model_core.CoreApis
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		apiModel, innerErr = dao.GetApiWithID(tx, id)
		if innerErr != nil {
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.ApiNotFound
			}
			log.Errorf("get api with id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if apiModel == nil {
			return errcode.ApiNotFound
		}

		// check if update api name or path is exist
		isUpdateNameOrPath := false
		if apiModel.Name != req.Name {
			isUpdateNameOrPath = true
		}
		if apiModel.Path != req.Path {
			isUpdateNameOrPath = true
		}
		if isUpdateNameOrPath {
			isExist, innerErr := dao.CheckApiNameOrPathIsExist(tx, req.Name, req.Path, &id)
			if innerErr != nil {
				log.Errorf("check api name or path is exist: %v", innerErr)
				return errcode.InternalServerErr.WithError(innerErr)
			}
			if isExist {
				return errcode.ApiNameOrPathAlreadyExists
			}
		}

		// update api
		if req.Status != 0 {
			apiModel.Status = model_core.ApiStatus(req.Status)
		}
		apiModel.Name = req.Name
		apiModel.Path = req.Path
		apiModel.Method = req.Method
		apiModel.Description = req.Description
		apiModel.ApiGroup = req.Group
		innerErr = tx.Save(apiModel).Error
		if innerErr != nil {
			log.Errorf("update api: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}

		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return ConvertApiModelToResponse(apiModel), errcode.OK
}

func (s *apiService) DeleteApi(ctx context.Context, id int) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		apiModel, innerErr := dao.GetApiWithID(tx, id)
		if innerErr != nil {
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.ApiNotFound
			}
			log.Errorf("get api with id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if apiModel == nil {
			return errcode.ApiNotFound
		}

		// delete api
		innerErr = tx.Delete(apiModel).Error
		if innerErr != nil {
			log.Errorf("delete api: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// delete api role relationship
		innerErr = dao.DeleteRoleApisByAPIID(tx, id, global.GSettings.RoleAssignAPIsPhysicalDelete)
		if innerErr != nil {
			log.Errorf("delete api role relationship: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}
