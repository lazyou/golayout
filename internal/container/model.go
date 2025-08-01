package container

import (
	"golayout/internal/model"
	"gorm.io/gorm"
)

// Model 数据库模型操作集中处, 方便注入后同意调用.
type Model struct {
	User model.UserModel
}

// 可灵活传参 newModel(db *gorm.DB, cache cache.Cache, key *key.Key, config *config.Config)
func newModel(db *gorm.DB) *Model {
	return &Model{
		model.NewUser(db),
	}
}
