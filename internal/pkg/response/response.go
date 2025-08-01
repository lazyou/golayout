package response

import (
	"net/http"

	"golayout/internal/pkg/e"

	"github.com/gin-gonic/gin"
)

type (
	Response struct {
	}
	Success struct {
		Status  uint8       `json:"status"`
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}
	Fail struct {
		Status  uint8       `json:"status"`
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}
)

func New() *Response {
	return &Response{}
}

func NewSuccess(data interface{}) *Success {
	return &Success{
		Status: e.StatusSuccess,
		Code:   e.Success,
		Data:   data,
	}
}

func NewFail(err error) *Fail {
	return &Fail{
		Status:  e.StatusFail,
		Code:    e.ErrDefault,
		Message: err.Error(),
	}
}

func NewFailOther(err error) *Fail {
	return &Fail{
		Status:  e.StatusFail,
		Code:    e.Error,
		Message: err.Error(),
	}
}

func (s *Response) Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, NewSuccess(data))
}

func (s *Response) SuccessMsgData(c *gin.Context, data interface{}, msg string) {
	c.JSON(http.StatusOK, &Success{
		Status:  e.StatusSuccess,
		Code:    e.Success,
		Data:    data,
		Message: msg,
	})
}

func (s *Response) SuccessMsg(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, &Success{
		Status:  e.StatusSuccess,
		Code:    e.Success,
		Message: msg,
	})
}

func (s *Response) Fail(c *gin.Context, err error) {
	c.JSON(http.StatusOK, NewFail(err))
}

func (s *Response) FailOther(c *gin.Context, err error) {
	c.JSON(http.StatusOK, NewFailOther(err))
}

func (s *Response) FailWithCode(c *gin.Context, code int) {
	c.JSON(http.StatusOK, Fail{
		Status:  e.StatusFail,
		Code:    code,
		Message: e.Message(code),
	})
}

func (s *Response) FailWithStatus(c *gin.Context, status, code int) {
	c.JSON(status, Fail{
		Status:  e.StatusFail,
		Code:    code,
		Message: e.Message(code),
	})
}

func (s *Response) FailWithData(c *gin.Context, code int, data interface{}) {
	c.JSON(http.StatusOK, Fail{
		Status:  e.StatusFail,
		Code:    code,
		Message: e.Message(code),
		Data:    data,
	})
}
