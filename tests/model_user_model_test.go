package tests

import (
	"golayout/internal/model"
	"testing"
)

func newUserModel() model.UserModel {
	return testDi.Model.User
}

func TestUserModel_Updates(t *testing.T) {
	err := newUserModel().Updates(12335173, &model.User{
		Age: 18,
	})

	testPrintNameVal("err", err)
}
