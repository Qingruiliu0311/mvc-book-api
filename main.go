package main

import (
	"fmt"
	"log"

	"github.com/Qingruiliu0311/mvc-book-api/api"
	"github.com/Qingruiliu0311/mvc-book-api/config"
	"github.com/Qingruiliu0311/mvc-book-api/service"

	"github.com/gin-gonic/gin"
)

//mvc
//model - data layer
//view - present/json layer
//Service -- business logic layer

func main() {
	err := config.LoadConfig()
	if err != nil {
		log.Fatal("config initiation failed")
	}
	conf := config.Get()
	db := conf.DB.InitDB()
	svc := service.NewBookService(db)
	r := gin.Default()
	api.NewBookApiHandler(svc).Registry(r)
	addr := fmt.Sprintf("%s:%d", conf.App.Host, conf.App.Port)
	err = r.Run(addr)
	if err != nil {
		log.Println(err)
	}
}
