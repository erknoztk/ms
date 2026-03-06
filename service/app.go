package service

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type App struct {
	CustomerService *NewCustomerService
}

func GetApp(service *NewCustomerService) *App {

	return &App{

		CustomerService: service,
	}
}

func (a *App) PostHandler(c *gin.Context) {

	status, customer, err := a.CustomerService.createCustomer(c)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(status, customer)
}

func (a *App) GetHandler(c *gin.Context) {

	fmt.Println("app : GetHandler çağrıldı")

	status, customer, err := a.CustomerService.findCustomerById(c)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(status, customer)
}

func (a *App) PutHandler(c *gin.Context) {

	fmt.Println("app : PutHandler çağrıldı")

	status, customer, err := a.CustomerService.updateCustomerById(c)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	} // obje istiyor
	c.JSON(status, customer)

}

func (a *App) DeleteHandler(c *gin.Context) {

	fmt.Println("app : DeleteHandler çağrıldı")

	status, success, err := a.CustomerService.deleteCustomerById(c)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	} // obje istiyor
	c.IndentedJSON(status, gin.H{"success": success, "message": "Delete opretaion successfully."})
}
