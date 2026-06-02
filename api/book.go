package api

import (
	"errors"
	"net/http"

	"github.com/Qingruiliu0311/mvc-book-api/model"
	"github.com/Qingruiliu0311/mvc-book-api/response"
	"github.com/Qingruiliu0311/mvc-book-api/service"
	"github.com/rs/zerolog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewBookApiHandler(log *zerolog.Logger, svc *service.BookService) *BookApiHandler {
	return &BookApiHandler{
		svc: svc,
		log: log,
	}
}

type BookApiHandler struct {
	svc *service.BookService
	log *zerolog.Logger
}

func (c BookApiHandler) Registry(r *gin.Engine) {
	book := r.Group("v1/api/books")
	book.GET("", c.ListBookView)
	book.GET("/:id", c.GetBookView)
	book.POST("", c.PostBookView)
	book.PUT("/:id", c.UpdateBookView)
	book.DELETE("/:id", c.DeleteBookView)
}

func (c BookApiHandler) GetBookView(ctx *gin.Context) {
	id := ctx.Param("id")
	b1, err := c.svc.GetBookService(ctx, model.GetBookRequest{Id: id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	response.Success(ctx, b1)
}

func (c BookApiHandler) PostBookView(ctx *gin.Context) {
	ins := &model.Book{}
	err := ctx.ShouldBind(ins)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// b1, err := c.svc.CreateBookService(ctx, ins)
	b1, err := c.svc.CreateBookService(ctx, &model.PostBookRequest{Book: *ins})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response.Success(ctx, b1)
}

func (c BookApiHandler) UpdateBookView(ctx *gin.Context) {

	ins := &model.UpdateBookRequest{}
	err := ctx.ShouldBind(ins)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ins.Id = ctx.Param("id")
	b1, err := c.svc.UpdateBookService(ctx, ins)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	response.Success(ctx, b1)
}

func (c BookApiHandler) DeleteBookView(ctx *gin.Context) {
	ins := &model.DeleteBookRequest{Id: ctx.Param("id")}
	b1, err := c.svc.DeleteBookService(ctx, ins)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	response.Success(ctx, b1)
}

func (c BookApiHandler) ListBookView(ctx *gin.Context) {
	b1, err := c.svc.ListBookService(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response.Success(ctx, b1)
}
