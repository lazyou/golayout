package signature

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"sort"
	"strings"
)

type (
	Signature struct {
	}
	Params struct {
		Path      string
		Method    string
		Body      string
		NonceStr  string
		Timestamp string
		Key       string
	}
)

func New() *Signature {
	return &Signature{}
}

// Generate 生成签名
func (s *Signature) Generate(r *Params) (string, string) {
	var (
		buffer strings.Builder
		h      hash.Hash
	)
	buffer.WriteString("path=")
	buffer.WriteString(r.Path)
	buffer.WriteString("&method=")
	buffer.WriteString(r.Method)
	buffer.WriteString("&body=")
	buffer.WriteString(r.Body)
	buffer.WriteString("&key=")
	buffer.WriteString(r.Key)
	buffer.WriteString("&noncestr=")
	buffer.WriteString(r.NonceStr)
	buffer.WriteString("&timestamp=")
	buffer.WriteString(r.Timestamp)

	h = hmac.New(sha256.New, []byte(r.Key))
	h.Write([]byte(buffer.String()))

	return strings.ToUpper(hex.EncodeToString(h.Sum(nil))), buffer.String()
}

// BuildParams like php http_build_query but not do url_encode.
func (s *Signature) BuildParams(v map[string]interface{}) string {
	if v == nil {
		return ""
	}

	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	var buf bytes.Buffer
	for _, k := range keys {
		if buf.Len() > 0 {
			buf.WriteByte('&')
		}

		buf.WriteString(k)
		buf.WriteByte('=')
		switch vv := v[k].(type) {
		case string:
			if vv == "" {
				continue
			}
			buf.WriteString(vv)
		case uint:
			buf.WriteString(fmt.Sprintf("%d", int(vv)))
		case int:
			buf.WriteString(fmt.Sprintf("%d", int(vv)))
		case bool:
			if vv {
				buf.WriteString("1")
			} else {
				buf.WriteString("0")
			}
		default:
			panic("params type not supported")
		}
	}
	return buf.String()
}
