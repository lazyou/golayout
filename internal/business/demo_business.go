package business

import (
	"golayout/internal/container"
)

type DemoBusiness struct {
	di *container.Container
}

func NewDemoBusiness(di *container.Container) *DemoBusiness {
	return &DemoBusiness{di}
}

func (s *DemoBusiness) GetName(name string) string {
	s.di.Logger.Sugar().Infof("DemoBusiness GetName")

	return name
}
