package tests

import (
	"golayout/internal/business"
	"testing"
)

func newDemoBusiness() *business.DemoBusiness {
	return business.NewDemoBusiness(testDi)
}

func TestDemoBusiness_GetName(t *testing.T) {
	name := newDemoBusiness().GetName("xxx")
	t.Log(name)
}
