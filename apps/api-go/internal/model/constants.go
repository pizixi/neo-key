package model

const (
	ErrorBadRequest        = 10001
	ErrorUnauthorized      = 10002
	ErrorForbidden         = 10003
	ErrorNotFound          = 10004
	ErrorTooManyRequests   = 10005
	ErrorServerError       = 10006
	ErrorMaintenance       = 10007
	ErrorUsernameExists    = 20001
	ErrorEmailExists       = 20002
	ErrorCaptchaInvalid    = 20003
	ErrorInvalidCredential = 20004
	ErrorOldPasswordWrong  = 20005
	ErrorAccountDisabled   = 20006
	ErrorAccountLocked     = 20007
	ErrorProductNotFound   = 30001
	ErrorInsufficientStock = 30002
	ErrorSpecNotFound      = 30003
	ErrorPurchaseLimit     = 30004
	ErrorSpecHasCardKeys   = 30005
	ErrorSpecNameDuplicate = 30006
	ErrorOrderNotFound     = 40001
	ErrorOrderExpired      = 40002
	ErrorOrderNotPaid      = 40003
	ErrorOrderOutOfStock   = 40004
	ErrorOrderDelivered    = 40005
	ErrorOrderLimit        = 40006
	ErrorUnpaidOrderExists = 40007
	ErrorCartEmpty         = 40008
	ErrorChannelUnavailable = 50001
	ErrorWebhookVerifyFail  = 50002
	ErrorTxidInvalidFormat  = 50003
	ErrorTxidAlreadyUsed    = 50004
	ErrorTxidVerifyFailed   = 50005
	ErrorOrderNotUSDT       = 50006
	ErrorTurnstileFailed    = 60001
	ErrorDeviceRateLimited  = 60002
	ErrorCategoryExists     = 70001
	ErrorCategoryHasProduct = 70002
	ErrorCardKeyFormat      = 70003
	ErrorCardKeyDuplicate   = 70004
	ErrorPaymentIncomplete  = 70005
)

const (
	UserRoleUser  = "USER"
	UserRoleAdmin = "ADMIN"
)

const (
	OrderStatusPending   = "PENDING"
	OrderStatusPaid      = "PAID"
	OrderStatusDelivered = "DELIVERED"
	OrderStatusExpired   = "EXPIRED"
)

const (
	OrderTypeDirect = "DIRECT"
	OrderTypeCart   = "CART"
)

const (
	CardKeyStatusAvailable = "AVAILABLE"
	CardKeyStatusLocked    = "LOCKED"
	CardKeyStatusSold      = "SOLD"
	CardKeyStatusInvalid   = "INVALID"
)
