package middleware

import (
	"golayout/internal/container"
)

// Middleware 所有中间件都放这里, 统一调用
type Middleware struct {
	Signature *Signature
}

func New(c *container.Container) *Middleware {
	return &Middleware{
		Signature: NewSignature(c),
	}
}
