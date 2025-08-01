package hash

import (
	"crypto/md5"
	"encoding/hex"
)

type Hash struct {
}

func New() *Hash {
	return &Hash{}
}

func (Hash) MD5IfNoEmpty(text string) string {
	if len(text) == 0 {
		return text
	}

	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

func (Hash) MD5IfNeed(text string) string {
	if len(text) == 32 {
		return text
	}

	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

func (Hash) MD5(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}
