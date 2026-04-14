package service

import (
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/neo-key/api-go/internal/util"
)

type AuthService struct {
	baseService
	jwt      *util.JWTUtil
	password *util.PasswordUtil
	captcha  *util.CaptchaUtil
	cart     *CartService
}

type UserService struct {
	baseService
	password *util.PasswordUtil
}

func (s *AuthService) GenerateCaptcha() (util.CaptchaResult, error) {
	return s.captcha.Generate()
}

func (s *AuthService) Register(payload map[string]any) (map[string]any, error) {
	if !s.captcha.Verify(asString(payload["captcha_id"]), asString(payload["captcha"])) {
		return nil, common.NewError(model.ErrorCaptchaInvalid, "验证码错误或已过期")
	}

	username := asString(payload["username"])
	email := asString(payload["email"])
	var count int64
	if err := s.db.Model(&model.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, common.NewError(model.ErrorUsernameExists, "用户名已存在")
	}
	if err := s.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, common.NewError(model.ErrorEmailExists, "该邮箱已注册")
	}

	encoded, err := s.password.Encode(asString(payload["password"]))
	if err != nil {
		return nil, err
	}
	user := model.User{
		Username:     username,
		Email:        email,
		PasswordHash: encoded,
		Role:         model.UserRoleUser,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	token, err := s.jwt.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}
	return map[string]any{"token": token, "user": userProfile(user)}, nil
}

func (s *AuthService) Login(payload map[string]any, sessionToken string) (map[string]any, error) {
	account := asString(payload["account"])
	var user model.User
	if err := s.db.Where("username = ? OR email = ?", account, account).Take(&user).Error; err != nil {
		return nil, common.NewError(model.ErrorInvalidCredential, "用户名或密码错误")
	}
	if user.IsDeleted == 1 {
		return nil, common.NewError(model.ErrorAccountDisabled, "该账号已被禁用")
	}
	if user.LockUntil != nil && user.LockUntil.After(time.Now()) {
		remain := int(time.Until(*user.LockUntil).Minutes()) + 1
		return nil, common.NewError(model.ErrorAccountLocked, "账号已被锁定，请 "+strconv.Itoa(remain)+" 分钟后再试")
	}
	if user.LockUntil != nil && user.LockUntil.Before(time.Now()) {
		user.LockUntil = nil
		user.FailedLoginAttempts = 0
	}
	if !s.password.Matches(asString(payload["password"]), user.PasswordHash) {
		user.FailedLoginAttempts++
		if user.FailedLoginAttempts >= 5 {
			lockUntil := time.Now().Add(15 * time.Minute)
			user.LockUntil = &lockUntil
			if err := s.db.Save(&user).Error; err != nil {
				return nil, err
			}
			return nil, common.NewError(model.ErrorAccountLocked, "连续登录失败 5 次，账号已锁定 15 分钟")
		}
		if err := s.db.Save(&user).Error; err != nil {
			return nil, err
		}
		return nil, common.NewError(model.ErrorInvalidCredential, "用户名或密码错误")
	}
	if user.FailedLoginAttempts > 0 || user.LockUntil != nil {
		user.FailedLoginAttempts = 0
		user.LockUntil = nil
		if err := s.db.Save(&user).Error; err != nil {
			return nil, err
		}
	}
	if sessionToken != "" {
		_ = s.cart.mergeGuestCart(user.ID, sessionToken)
	}
	token, err := s.jwt.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}
	return map[string]any{"token": token, "user": userProfile(user)}, nil
}

func (s *AuthService) Logout() error {
	return nil
}

func (s *UserService) GetProfile(userID uuid.UUID) (map[string]any, error) {
	var user model.User
	if err := s.db.Where("id = ?", userID).Take(&user).Error; err != nil {
		return nil, common.NewError(model.ErrorNotFound, "用户不存在")
	}
	return userProfile(user), nil
}

func (s *UserService) ChangePassword(userID uuid.UUID, payload map[string]any) error {
	var user model.User
	if err := s.db.Where("id = ?", userID).Take(&user).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "用户不存在")
	}
	if !s.password.Matches(asString(payload["old_password"]), user.PasswordHash) {
		return common.NewError(model.ErrorOldPasswordWrong, "原密码错误")
	}
	encoded, err := s.password.Encode(asString(payload["new_password"]))
	if err != nil {
		return err
	}
	user.PasswordHash = encoded
	return s.db.Save(&user).Error
}

func (s *UserService) GetOrders(userID uuid.UUID, status string, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.Order{}).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var orders []model.Order
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error; err != nil {
		return common.PageResult{}, err
	}
	now := time.Now()
	list := make([]any, 0, len(orders))
	for _, order := range orders {
		if order.Status == model.OrderStatusPending && order.ExpiresAt != nil && order.ExpiresAt.Before(now) {
			order.Status = model.OrderStatusExpired
			_ = s.db.Save(&order).Error
		}
		list = append(list, userOrderBrief(order))
	}
	return common.NewPageResult(list, page, pageSize, total), nil
}

func (s *UserService) GetPoints(userID uuid.UUID, page, pageSize int) (map[string]any, error) {
	page, pageSize = pageLimit(page, pageSize)
	var user model.User
	if err := s.db.Where("id = ?", userID).Take(&user).Error; err != nil {
		return nil, common.NewError(model.ErrorNotFound, "用户不存在")
	}

	query := s.db.Model(&model.PointsLog{}).Where("user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var logs []model.PointsLog
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs).Error; err != nil {
		return nil, err
	}
	return map[string]any{
		"total_points": user.Points,
		"list":         logs,
		"pagination":   common.Pagination{Page: page, PageSize: pageSize, Total: total},
	}, nil
}

func userProfile(user model.User) map[string]any {
	return map[string]any{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"role":       user.Role,
		"points":     user.Points,
		"created_at": user.CreatedAt,
	}
}

func userOrderBrief(order model.Order) map[string]any {
	return map[string]any{
		"id":             order.ID,
		"total_amount":   order.TotalAmount,
		"actual_amount":  order.ActualAmount,
		"status":         order.Status,
		"order_type":     order.OrderType,
		"payment_method": order.PaymentMethod,
		"created_at":     order.CreatedAt,
	}
}
