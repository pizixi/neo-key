package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/service"
	"github.com/neo-key/api-go/internal/util"
	"gorm.io/gorm"
)

type Handler struct {
	Config   config.Config
	DB       *gorm.DB
	Services *service.Services
	JWT      *util.JWTUtil
}

type AppHandler func(*gin.Context) (any, error)

func Wrap(fn AppHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := fn(c)
		if err != nil {
			RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, common.Success(data))
	}
}

func RespondError(c *gin.Context, err error) {
	if business, ok := err.(*common.BusinessError); ok {
		c.JSON(business.HTTPStatus, common.ErrorResponse(business.Code, business.Message, business.Params))
		return
	}
	c.JSON(http.StatusInternalServerError, common.ErrorResponse(10006, "System error, please try again later", nil))
}

func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(defaultString(c.DefaultQuery("page", "1"), "1"))
	pageSize, _ := strconv.Atoi(defaultString(c.DefaultQuery("page_size", "20"), "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return page, pageSize
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, error) {
	return uuid.Parse(c.Param(name))
}

func parseOptionalUUIDQuery(c *gin.Context, name string) (*uuid.UUID, error) {
	value := c.Query(name)
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
