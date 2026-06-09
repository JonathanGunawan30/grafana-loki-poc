package impl

import (
	"context"
	"jonathangunawan30/rately/internal/entity/converter"
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/model"
	"jonathangunawan30/rately/internal/repository"
	"jonathangunawan30/rately/internal/tx"
	"jonathangunawan30/rately/internal/usecase"

	"github.com/sirupsen/logrus"
)

type ProductUsecase struct {
	log               *logrus.Logger
	tx                tx.TxManager
	productRepository repository.ProductRepository
}

func NewProductUsecase(log *logrus.Logger, tx tx.TxManager, productRepository repository.ProductRepository) usecase.ProductUsecase {
	return &ProductUsecase{log: log, tx: tx, productRepository: productRepository}
}

func (p *ProductUsecase) Create(ctx context.Context, request *request.ProductCreateRequest) (*response.ProductResponse, error) {
	productResponse := &response.ProductResponse{}
	err := p.tx.RunInTx(ctx, func(ctx context.Context) error {

		product := &model.Product{
			UserID:      request.UserID,
			Name:        request.Name,
			Description: request.Description,
			Price:       request.Price,
			Stock:       request.Stock,
		}

		product, err := p.productRepository.Save(ctx, product)
		if err != nil {
			p.log.Errorf("failed to save product: %v", err)
			return err
		}

		productResponse = converter.ToProductResponse(product)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return productResponse, nil
}

func (p *ProductUsecase) GetAll(ctx context.Context) ([]*response.ProductResponse, error) {
	var productResponses []*response.ProductResponse

	err := p.tx.RunInTx(ctx, func(ctx context.Context) error {
		products, err := p.productRepository.GetAll(ctx)
		if err != nil {
			p.log.Errorf("failed to get all products: %v", err)
			return err
		}

		productResponses = converter.ToProductResponses(products)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return productResponses, nil
}

func (p *ProductUsecase) GetDetail(ctx context.Context, productID int) (*response.ProductResponse, error) {
	productResponse := &response.ProductResponse{}
	err := p.tx.RunInTx(ctx, func(ctx context.Context) error {
		product, err := p.productRepository.GetDetail(ctx, productID)
		if err != nil {
			p.log.Errorf("failed to get product detail: %v", err)
			return err
		}

		productResponse = converter.ToProductResponse(product)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return productResponse, nil
}

func (p *ProductUsecase) Update(ctx context.Context, updateRequest *request.ProductUpdateRequest) (*response.ProductResponse, error) {
	productResponse := &response.ProductResponse{}
	err := p.tx.RunInTx(ctx, func(ctx context.Context) error {

		product := &model.Product{
			ID:          updateRequest.ID,
			UserID:      updateRequest.UserID,
			Name:        updateRequest.Name,
			Description: updateRequest.Description,
			Price:       updateRequest.Price,
			Stock:       updateRequest.Stock,
		}

		product, err := p.productRepository.Update(ctx, product)
		if err != nil {
			p.log.Errorf("failed to update product: %v", err)
			return err
		}

		productResponse = converter.ToProductResponse(product)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return productResponse, nil
}

func (p *ProductUsecase) Delete(ctx context.Context, productID, userID int) error {
	return p.tx.RunInTx(ctx, func(ctx context.Context) error {
		err := p.productRepository.Delete(ctx, productID, userID)
		if err != nil {
			p.log.Errorf("failed to delete product: %v", err)
		}
		return err
	})
}
