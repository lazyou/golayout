package request

import (
	"bytes"
	"encoding/json"
	"go.uber.org/zap"
	"io"
	"net/http"
)

type (
	QueryField map[string]string

	Request struct {
		logger *zap.Logger
	}
)

func NewRequest(logger *zap.Logger) *Request {
	return &Request{logger}
}

func (s *Request) HTTPGet(uri string, query QueryField) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	if len(query) > 0 {
		q := req.URL.Query()
		for key, val := range query {
			q.Add(key, val)
		}
		req.URL.RawQuery = q.Encode()
	}

	response, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			s.logger.Sugar().Errorf("http get close boday err:%v", err)
		}
	}(response.Body)

	return io.ReadAll(response.Body)
}

func (s *Request) HTTPPost(url string, data interface{}) ([]byte, error) {
	jsonStr, _ := json.Marshal(data)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonStr))
	req.Header.Add("content-type", "application/json")

	if err != nil {
		return nil, err
	}

	response, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			s.logger.Sugar().Errorf("http post close body err:%v", err)
		}
	}(response.Body)

	return io.ReadAll(response.Body)
}

// HTTPGetV2 在方法 HTTPGet 的基础上返回响应本身, 用于需要判断 状态码的业务
func (s *Request) HTTPGetV2(uri string, query QueryField) (*http.Response, []byte, error) {
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, nil, err
	}

	if len(query) > 0 {
		q := req.URL.Query()
		for key, val := range query {
			q.Add(key, val)
		}
		req.URL.RawQuery = q.Encode()
	}

	response, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, nil, err
	}

	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			s.logger.Sugar().Errorf("http get close boday err:%v", err)
		}
	}(response.Body)

	bodyBytes, err := io.ReadAll(response.Body)

	return response, bodyBytes, err
}
