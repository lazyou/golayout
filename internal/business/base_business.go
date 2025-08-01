package business

import (
	"golayout/internal/container"
)

type BaseBusiness struct {
	di           *container.Container
	DemoBusiness *DemoBusiness
}

func NewBaseBusiness(c *container.Container) *BaseBusiness {
	return &BaseBusiness{
		c,
		NewDemoBusiness(c),
	}
}

// IsAdult 是否成年
func (s *BaseBusiness) IsAdult(age int) bool {
	s.di.Logger.Sugar().Info("BaseBusiness IsAdult")
	if age >= 18 {
		return true
	}

	s.DemoBusiness.GetName("lll")

	return false
}
