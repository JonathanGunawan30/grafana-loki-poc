package impl

import (
	"context"
	"errors"
	errRepo "jonathangunawan30/rately/internal/error"
	"jonathangunawan30/rately/internal/model"
	"jonathangunawan30/rately/internal/repository"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ProductRepository struct {
	log  *logrus.Logger
	base *repository.BaseRepository
}

func NewProductRepository(log *logrus.Logger, base *repository.BaseRepository) repository.ProductRepository {
	return &ProductRepository{log: log, base: base}
}

func (p *ProductRepository) Save(ctx context.Context, product *model.Product) (*model.Product, error) {
	if err := p.base.GetDB(ctx).WithContext(ctx).Create(product).Error; err != nil {
		return nil, err
	}
	return product, nil
}

func (p *ProductRepository) GetAll(ctx context.Context) ([]*model.Product, error) {
	var products []*model.Product
	if err := p.base.GetDB(ctx).WithContext(ctx).Preload("Reviews").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (p *ProductRepository) GetDetail(ctx context.Context, productID int) (*model.Product, error) {
	product := &model.Product{}
	if err := p.base.GetDB(ctx).WithContext(ctx).Preload("Reviews").Where("id = ?", productID).First(product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errRepo.ErrProductNotFound
		}
		return nil, err
	}

	return product, nil
}

func (p *ProductRepository) Update(ctx context.Context, product *model.Product) (*model.Product, error) {
	result := p.base.GetDB(ctx).WithContext(ctx).Where("id = ? AND user_id = ?", product.ID, product.UserID).Updates(product)

	if result.RowsAffected == 0 {
		return nil, errRepo.ErrProductNotFound
	}

	if result.Error != nil {
		return nil, result.Error
	}

	detail, err := p.GetDetail(ctx, product.ID)
	if err != nil {
		return nil, err
	}

	return detail, nil
}

func (p *ProductRepository) Delete(ctx context.Context, productID, userID int) error {
	result := p.base.GetDB(ctx).WithContext(ctx).Where("id = ? AND user_id = ?", productID, userID).Delete(&model.Product{})

	if result.RowsAffected == 0 {
		return errRepo.ErrProductNotFound
	}

	return result.Error
}
