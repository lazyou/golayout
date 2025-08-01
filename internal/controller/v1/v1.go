package v1

import (
	"golayout/internal/container"
)

type Controller struct {
	*container.Container
	DemoController *DemoController
}

func New(di *container.Container) *Controller {
	return &Controller{
		di,
		NewDemoController(di),
	}
}
