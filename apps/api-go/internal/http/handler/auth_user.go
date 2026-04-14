package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/neo-key/api-go/internal/common"
)

const currentUserKey = "currentUser"

func currentUser(c *gin.Context) *common.UserInfo {
	value, ok := c.Get(currentUserKey)
	if !ok {
		return nil
	}
	user, _ := value.(*common.UserInfo)
	return user
}

func (h *Handler) GetCaptcha(c *gin.Context) (any, error) {
	return h.Services.Auth.GenerateCaptcha()
}

func (h *Handler) Register(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(10001, "请求参数错误")
	}
	return h.Services.Auth.Register(payload)
}

func (h *Handler) Login(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(10001, "请求参数错误")
	}
	return h.Services.Auth.Login(payload, c.GetHeader("X-Session-Token"))
}

func (h *Handler) Logout(c *gin.Context) (any, error) {
	return nil, h.Services.Auth.Logout()
}

func (h *Handler) UserProfile(c *gin.Context) (any, error) {
	user := currentUser(c)
	return h.Services.User.GetProfile(user.UserID)
}

func (h *Handler) ChangePassword(c *gin.Context) (any, error) {
	user := currentUser(c)
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(10001, "请求参数错误")
	}
	return nil, h.Services.User.ChangePassword(user.UserID, payload)
}

func (h *Handler) UserOrders(c *gin.Context) (any, error) {
	user := currentUser(c)
	page, pageSize := parsePage(c)
	return h.Services.User.GetOrders(user.UserID, c.Query("status"), page, pageSize)
}

func (h *Handler) UserPoints(c *gin.Context) (any, error) {
	user := currentUser(c)
	page, pageSize := parsePage(c)
	return h.Services.User.GetPoints(user.UserID, page, pageSize)
}
