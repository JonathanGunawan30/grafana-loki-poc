package model

import "time"

type Product struct {
	ID          int        `gorm:"column:id;primaryKey;<-:false;autoIncrement"`
	UserID      int        `gorm:"column:user_id;not null"`
	Name        string     `gorm:"column:name;not null"`
	Description *string    `gorm:"column:description"`
	Price       int64      `gorm:"column:price;not null"`
	Stock       int        `gorm:"column:stock;not null"`
	CreatedAt   *time.Time `gorm:"column:created_at"`
	UpdatedAt   *time.Time `gorm:"column:updated_at"`

	User    User      `gorm:"foreignKey:UserID;references:ID"`
	Reviews []*Review `gorm:"foreignKey:ProductID"`
}

func (p *Product) TableName() string {
	return "products"
}
