package tests

import (
	"golayout/internal/business"
	"testing"
)

func newBaseBusiness() *business.BaseBusiness {
	return business.NewBaseBusiness(testDi)
}

func TestBaseBusiness_IsAdult(t *testing.T) {
	isAdult := newBaseBusiness().IsAdult(10)
	t.Log(isAdult)
}
