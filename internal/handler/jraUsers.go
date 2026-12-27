package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/copier"
	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"github.com/go-dev-frame/sponge/pkg/logger"
	"github.com/go-dev-frame/sponge/pkg/utils"

	"jra/internal/cache"
	"jra/internal/dao"
	"jra/internal/database"
	"jra/internal/ecode"
	"jra/internal/model"
	"jra/internal/types"
)

var _ JraUsersHandler = (*jraUsersHandler)(nil)

// JraUsersHandler defining the handler interface
type JraUsersHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraUsersHandler struct {
	iDao dao.JraUsersDao
}

// NewJraUsersHandler creating the handler interface
func NewJraUsersHandler() JraUsersHandler {
	return &jraUsersHandler{
		iDao: dao.NewJraUsersDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraUsersCache(database.GetCacheType()),
		),
	}
}

// Create a new jraUsers
// @Summary Create a new jraUsers
// @Description Creates a new jraUsers entity using the provided data in the request body.
// @Tags jraUsers
// @Accept json
// @Produce json
// @Param data body types.CreateJraUsersRequest true "jraUsers information"
// @Success 200 {object} types.CreateJraUsersReply{}
// @Router /api/v1/jraUsers [post]
// @Security BearerAuth
func (h *jraUsersHandler) Create(c *gin.Context) {
	form := &types.CreateJraUsersRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraUsers := &model.JraUsers{}
	err = copier.Copy(jraUsers, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraUsers)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraUsers)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraUsers.ID})
}

// DeleteByID delete a jraUsers by id
// @Summary Delete a jraUsers by id
// @Description Deletes a existing jraUsers identified by the given id in the path.
// @Tags jraUsers
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraUsersByIDReply{}
// @Router /api/v1/jraUsers/{id} [delete]
// @Security BearerAuth
func (h *jraUsersHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraUsersIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	err := h.iDao.DeleteByID(ctx, id)
	if err != nil {
		logger.Error("DeleteByID error", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// UpdateByID update a jraUsers by id
// @Summary Update a jraUsers by id
// @Description Updates the specified jraUsers by given id in the path, support partial update.
// @Tags jraUsers
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraUsersByIDRequest true "jraUsers information"
// @Success 200 {object} types.UpdateJraUsersByIDReply{}
// @Router /api/v1/jraUsers/{id} [put]
// @Security BearerAuth
func (h *jraUsersHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraUsersIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraUsersByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraUsers := &model.JraUsers{}
	err = copier.Copy(jraUsers, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraUsers)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraUsers)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraUsers by id
// @Summary Get a jraUsers by id
// @Description Gets detailed information of a jraUsers specified by the given id in the path.
// @Tags jraUsers
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraUsersByIDReply{}
// @Router /api/v1/jraUsers/{id} [get]
// @Security BearerAuth
func (h *jraUsersHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraUsersIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraUsers, err := h.iDao.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			logger.Warn("GetByID not found", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
			response.Error(c, ecode.NotFound)
		} else {
			logger.Error("GetByID error", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
			response.Output(c, ecode.InternalServerError.ToHTTPCode())
		}
		return
	}

	data := &types.JraUsersObjDetail{}
	err = copier.Copy(data, jraUsers)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraUsers)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraUsers": data})
}

// List get a paginated list of jraUserss by custom conditions
// @Summary Get a paginated list of jraUserss by custom conditions
// @Description Returns a paginated list of jraUsers based on query filters, including page number and size.
// @Tags jraUsers
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraUserssReply{}
// @Router /api/v1/jraUsers/list [post]
// @Security BearerAuth
func (h *jraUsersHandler) List(c *gin.Context) {
	form := &types.ListJraUserssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraUserss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraUserss(jraUserss)
	if err != nil {
		response.Error(c, ecode.ErrListJraUsers)
		return
	}

	response.Success(c, gin.H{
		"jraUserss": data,
		"total":        total,
	})
}

func getJraUsersIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraUsers(jraUsers *model.JraUsers) (*types.JraUsersObjDetail, error) {
	data := &types.JraUsersObjDetail{}
	err := copier.Copy(data, jraUsers)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraUserss(fromValues []*model.JraUsers) ([]*types.JraUsersObjDetail, error) {
	toValues := []*types.JraUsersObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraUsers(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
