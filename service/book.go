package service

import (
	"context"

	"github.com/Qingruiliu0311/mvc-book-api/model"
	"github.com/rs/zerolog"

	"gorm.io/gorm"
)

type BookService struct {
	db  *gorm.DB
	log *zerolog.Logger
}

func NewBookService(logger *zerolog.Logger, db *gorm.DB) *BookService {
	return &BookService{
		db:  db,
		log: logger,
	}
}

func (c *BookService) GetBookService(ctx context.Context, req model.GetBookRequest) (*model.Book, error) {
	ins := &model.Book{}
	result := c.db.WithContext(ctx).Where("id=?", req).Take(ins)
	if result.Error != nil {
		return nil, result.Error
	}

	return ins, nil
}

func (c *BookService) ListBookService(ctx context.Context) (*[]model.Book, error) {
	ins := &[]model.Book{}
	result := c.db.WithContext(ctx).Find(&ins)
	if result.Error != nil {
		return nil, result.Error
	}
	return ins, nil
}

func (c *BookService) CreateBookService(ctx context.Context, req *model.PostBookRequest) (*model.Book, error) {
	result := c.db.WithContext(ctx).Save(&req)
	if result.Error != nil {
		return nil, result.Error
	}

	return &req.Book, nil
}

func (c *BookService) UpdateBookService(ctx context.Context, req *model.UpdateBookRequest) (*model.Book, error) {

	result := c.db.Model(&model.Book{}).WithContext(ctx).Where("id=?", req.Id).Updates(req)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	updatedIns := &model.Book{}
	updatedResult := c.db.WithContext(ctx).Where("id=?", req.Id).Take(&updatedIns)
	if updatedResult.Error != nil {
		return nil, updatedResult.Error
	}
	return updatedIns, nil
}

func (c *BookService) DeleteBookService(ctx context.Context, req *model.DeleteBookRequest) (*string, error) {
	result := c.db.WithContext(ctx).Delete(&model.Book{}, req.Id)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	deletedIns := req.Id

	return &deletedIns, nil
}
