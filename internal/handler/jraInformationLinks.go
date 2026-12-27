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

var _ JraInformationLinksHandler = (*jraInformationLinksHandler)(nil)

// JraInformationLinksHandler defining the handler interface
type JraInformationLinksHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraInformationLinksHandler struct {
	iDao dao.JraInformationLinksDao
}

// NewJraInformationLinksHandler creating the handler interface
func NewJraInformationLinksHandler() JraInformationLinksHandler {
	return &jraInformationLinksHandler{
		iDao: dao.NewJraInformationLinksDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraInformationLinksCache(database.GetCacheType()),
		),
	}
}

// Create a new jraInformationLinks
// @Summary Create a new jraInformationLinks
// @Description Creates a new jraInformationLinks entity using the provided data in the request body.
// @Tags jraInformationLinks
// @Accept json
// @Produce json
// @Param data body types.CreateJraInformationLinksRequest true "jraInformationLinks information"
// @Success 200 {object} types.CreateJraInformationLinksReply{}
// @Router /api/v1/jraInformationLinks [post]
// @Security BearerAuth
func (h *jraInformationLinksHandler) Create(c *gin.Context) {
	form := &types.CreateJraInformationLinksRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraInformationLinks := &model.JraInformationLinks{}
	err = copier.Copy(jraInformationLinks, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraInformationLinks)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraInformationLinks)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraInformationLinks.ID})
}

// DeleteByID delete a jraInformationLinks by id
// @Summary Delete a jraInformationLinks by id
// @Description Deletes a existing jraInformationLinks identified by the given id in the path.
// @Tags jraInformationLinks
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraInformationLinksByIDReply{}
// @Router /api/v1/jraInformationLinks/{id} [delete]
// @Security BearerAuth
func (h *jraInformationLinksHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraInformationLinksIDFromPath(c)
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

// UpdateByID update a jraInformationLinks by id
// @Summary Update a jraInformationLinks by id
// @Description Updates the specified jraInformationLinks by given id in the path, support partial update.
// @Tags jraInformationLinks
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraInformationLinksByIDRequest true "jraInformationLinks information"
// @Success 200 {object} types.UpdateJraInformationLinksByIDReply{}
// @Router /api/v1/jraInformationLinks/{id} [put]
// @Security BearerAuth
func (h *jraInformationLinksHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraInformationLinksIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraInformationLinksByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraInformationLinks := &model.JraInformationLinks{}
	err = copier.Copy(jraInformationLinks, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraInformationLinks)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraInformationLinks)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraInformationLinks by id
// @Summary Get a jraInformationLinks by id
// @Description Gets detailed information of a jraInformationLinks specified by the given id in the path.
// @Tags jraInformationLinks
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraInformationLinksByIDReply{}
// @Router /api/v1/jraInformationLinks/{id} [get]
// @Security BearerAuth
func (h *jraInformationLinksHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraInformationLinksIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraInformationLinks, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraInformationLinksObjDetail{}
	err = copier.Copy(data, jraInformationLinks)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraInformationLinks)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraInformationLinks": data})
}

// List get a paginated list of jraInformationLinkss by custom conditions
// @Summary Get a paginated list of jraInformationLinkss by custom conditions
// @Description Returns a paginated list of jraInformationLinks based on query filters, including page number and size.
// @Tags jraInformationLinks
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraInformationLinkssReply{}
// @Router /api/v1/jraInformationLinks/list [post]
// @Security BearerAuth
func (h *jraInformationLinksHandler) List(c *gin.Context) {
	form := &types.ListJraInformationLinkssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraInformationLinkss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraInformationLinkss(jraInformationLinkss)
	if err != nil {
		response.Error(c, ecode.ErrListJraInformationLinks)
		return
	}

	response.Success(c, gin.H{
		"jraInformationLinkss": data,
		"total":        total,
	})
}

func getJraInformationLinksIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraInformationLinks(jraInformationLinks *model.JraInformationLinks) (*types.JraInformationLinksObjDetail, error) {
	data := &types.JraInformationLinksObjDetail{}
	err := copier.Copy(data, jraInformationLinks)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraInformationLinkss(fromValues []*model.JraInformationLinks) ([]*types.JraInformationLinksObjDetail, error) {
	toValues := []*types.JraInformationLinksObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraInformationLinks(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
