package model

import (
	"gorm.io/gorm"
	"time"
)

type (
	// User 模型
	User struct {
		ID        uint   `gorm:"primaryKey"`
		Name      string `gorm:"column:name;type:varchar(191);not null;default:''"`
		Age       uint   `gorm:"column:age;type:int;not null;default:0"`
		CreatedAt time.Time
		UpdatedAt time.Time
		DeletedAt gorm.DeletedAt `gorm:"index"`
	}

	// UserModel User 模型操作接口, 声明操作方法 【总觉得这里没必要用接口了, 直接 userStore 写具体业务更省事?】
	UserModel interface {
		New() *User
		NewTs(tx *gorm.DB) UserModel
		Find(id interface{}) (*User, error)
		Updates(id int64, data *User) error
	}

	// userStore 实现 UserModel 实现接口的操作方法
	userStore struct {
		db *gorm.DB
	}
)

// TableName defines the table name
func (User) TableName() string {
	return "user"
}

// NewUser returns a new userStore - UserModel.
func NewUser(d *gorm.DB) UserModel {
	return &userStore{d}
}

// New return a new user instance.
func (s *userStore) New() *User {
	return &User{}
}

// NewTs return a new assets transaction instance.
func (s *userStore) NewTs(tx *gorm.DB) UserModel {
	return &userStore{tx}
}

func (s *userStore) Find(id interface{}) (*User, error) {
	out := s.New()
	err := s.db.Model(s.New()).Where("id = ?", id).First(out).Error
	if err == gorm.ErrRecordNotFound {
		err = nil
	}

	return out, err
}

func (s *userStore) Updates(id int64, data *User) error {
	return s.db.Model(s.New()).Where("id = ?", id).Updates(data).Error
}
