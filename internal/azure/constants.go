package azure

// Azure转录任务状态常量
const (
	// 任务状态
	StatusNotStarted = "NotStarted"
	StatusRunning    = "Running"
	StatusSucceeded  = "Succeeded"
	StatusFailed     = "Failed"

	// 错误代码
	ErrorCodeInvalidRequest      = "InvalidRequest"
	ErrorCodeUnauthorized        = "Unauthorized"
	ErrorCodeForbidden           = "Forbidden"
	ErrorCodeNotFound            = "NotFound"
	ErrorCodeTooManyRequests     = "TooManyRequests"
	ErrorCodeInternalServerError = "InternalServerError"
	ErrorCodeServiceUnavailable  = "ServiceUnavailable"

	// 错误消息模板
	ErrorMsgInvalidRequest      = "请求参数无效"
	ErrorMsgUnauthorized        = "API密钥无效或已过期"
	ErrorMsgForbidden           = "访问被拒绝"
	ErrorMsgNotFound            = "资源不存在"
	ErrorMsgTooManyRequests     = "请求频率过高，请稍后重试"
	ErrorMsgInternalServerError = "Azure服务内部错误"
	ErrorMsgServiceUnavailable  = "Azure服务暂时不可用"
)

// GetStatusDescription 获取状态描述
func GetStatusDescription(status string) string {
	switch status {
	case StatusNotStarted:
		return "未开始"
	case StatusRunning:
		return "处理中"
	case StatusSucceeded:
		return "已完成"
	case StatusFailed:
		return "失败"
	default:
		return "未知状态"
	}
}

// IsValidStatus 检查状态是否有效
func IsValidStatus(status string) bool {
	switch status {
	case StatusNotStarted, StatusRunning, StatusSucceeded, StatusFailed:
		return true
	default:
		return false
	}
}

// GetErrorDescription 获取错误代码描述
func GetErrorDescription(code string) string {
	switch code {
	case ErrorCodeInvalidRequest:
		return ErrorMsgInvalidRequest
	case ErrorCodeUnauthorized:
		return ErrorMsgUnauthorized
	case ErrorCodeForbidden:
		return ErrorMsgForbidden
	case ErrorCodeNotFound:
		return ErrorMsgNotFound
	case ErrorCodeTooManyRequests:
		return ErrorMsgTooManyRequests
	case ErrorCodeInternalServerError:
		return ErrorMsgInternalServerError
	case ErrorCodeServiceUnavailable:
		return ErrorMsgServiceUnavailable
	default:
		return "未知错误"
	}
}
