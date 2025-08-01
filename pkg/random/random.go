package random

import (
	"math/rand"
	"time"
)

type Random struct {
}

func New() *Random {
	return &Random{}
}

// NumberStr 随机生成数字字符串
func (Random) NumberStr(length int) string {
	bytes := []byte("0123456789")
	var result []byte
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < length; i++ {
		result = append(result, bytes[r.Intn(len(bytes))])
	}

	return string(result)
}
