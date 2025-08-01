package e

const (
	// StatusSuccess 状态码
	StatusSuccess = 1
	StatusFail    = 0

	// Success 通用错误
	Success       = 200
	Error         = 500
	InvalidParams = 400
	ErrAuth       = 401
	ErrSignature  = 422

	// ErrDefault 业务逻辑错误
	ErrDefault = 1001
)

var message = map[int]string{
	Success:       "ok",
	Error:         "fail",
	InvalidParams: "请求参数错误",
	ErrAuth:       "未授权",
	ErrSignature:  "签名验证失败",
}

// Message get error information based on the given Code.
func Message(code int) string {
	if msg, ok := message[code]; ok {
		return msg
	}

	return message[Error]
}
