package middleware

import (
	"bytes"
	"encoding/json"
	"golayout/internal/container"
	"golayout/internal/pkg/e"
	"golayout/pkg/signature"
	"io"

	"github.com/gin-gonic/gin"
)

type Signature struct {
	*container.Container
}

func NewSignature(container *container.Container) *Signature {
	return &Signature{container}
}

func (s *Signature) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.Config.Security.VerifySign {
			c.Next()
			return
		}

		noncestr := c.GetHeader("noncestr")
		timestamp := c.GetHeader("timestamp")
		if noncestr == "" || timestamp == "" || len(noncestr) != 16 {
			s.Response.FailWithCode(c, e.ErrSignature)
			c.Abort()
			return
		}

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			s.Response.Fail(c, err)
			c.Abort()
			return
		}

		var data map[string]interface{}
		if len(body) > 0 {
			err = json.Unmarshal(body, &data)
			if err != nil {
				s.Logger.Sugar().With(c).Errorf("签名JSON解析失败，错误信息: %v", err)
				s.Response.Fail(c, err)
				c.Abort()
				return
			}
			s.Logger.Sugar().Info("请求体: ", data)
		} else {
			data = nil
			s.Logger.Sugar().Info("请求体为空")
		}

		p := &signature.Params{
			Path:      c.Request.URL.Path,
			Method:    c.Request.Method,
			Body:      s.Signature.BuildParams(data),
			NonceStr:  noncestr,
			Timestamp: timestamp,
			Key:       s.Config.Security.Key,
		}
		sign, signStr := s.Signature.Generate(p)

		clientSign := c.GetHeader("sign")
		if sign != clientSign {
			s.Response.FailWithData(c, e.ErrSignature, map[string]interface{}{
				"server": map[string]interface{}{
					"data":    p,
					"signStr": signStr,
					"sign":    sign,
				},
				"client": map[string]interface{}{
					"data": data,
					"sign": clientSign,
				},
			})
			c.Abort()
			return
		}

		// 重写 body 以便后续读取.
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		c.Set("signatrue", sign)

		c.Next()
	}
}
