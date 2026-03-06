package main

import (
	"customer-service/db"
	"customer-service/repository"
	"customer-service/service"

	// "fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	// db ye bagla
	db := db.GetDB()

	// db den repository katmanı oluştur
	customerRepo := repository.NewCustomerRepo(db)

	// repositoryden service katmanını oluştur
	customerService := &service.NewCustomerService{
		Repo: customerRepo,
	}

	// service katmanıyla controller ( handler )
	a := service.GetApp(customerService)
	r := gin.Default()

	// handler
	r.POST("/customers", a.PostHandler)

	//fmt.Println("main : GetHandler çağrıldı")
	r.GET("/customers/:customerId", a.GetHandler)
	r.PUT("/customers/:customerId", a.PutHandler)
	r.DELETE("/customers/:customerId", a.DeleteHandler)

	r.Run("localhost:8080")
}
