package rand_num

import (
	"math/rand"
	"time"
)

func RandInt(min int, max int) int {
	rand.NewSource(time.Now().Unix())
	return min + rand.Intn(max-min)
}
