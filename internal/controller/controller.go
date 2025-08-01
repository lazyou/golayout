package controller

import (
	"golayout/internal/container"
	"golayout/internal/controller/v1"
)

type Controller struct {
	V1 *v1.Controller
}

func New(ctn *container.Container) *Controller {
	return &Controller{
		v1.New(ctn),
	}
}
