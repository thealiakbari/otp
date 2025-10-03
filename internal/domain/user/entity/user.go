package entity

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/db"
)

type User struct {
	db.UniversalModel
	Username    string `gorm:"column:username;type:varchar(255);not null;index" validate:"required"`
	PhoneNumber string `gorm:"column:phone_number;type:varchar(20);not null;index" validate:"required"`
}

func (u User) Validate(ctx context.Context) error {
	return nil
}
