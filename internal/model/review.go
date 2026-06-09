package model

import "time"

type Review struct {
	ID        int        `gorm:"column:id;primaryKey;autoIncrement;<-:false"`
	UserID    int        `gorm:"column:user_id;not null"`
	ProductID int        `gorm:"column:product_id;not null"`
	Rating    int8       `gorm:"column:rating;not null"`
	Comment   *string    `gorm:"column:comment"`
	CreatedAt *time.Time `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`

	User    User    `gorm:"foreignKey:UserID;references:ID"`
	Product Product `gorm:"foreignKey:ProductID;references:ID"`
}

func (r *Review) TableName() string {
	return "reviews"
}
