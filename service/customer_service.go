package service

import (
	"customer-service/models"
	"customer-service/repository"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NewCustomerService struct {
	Repo *repository.CustomerRepo
}

func (s *NewCustomerService) createCustomer(c *gin.Context) (int, *models.Customer, error) {
	var customer models.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		return http.StatusBadRequest, nil, err
	}

	if len(customer.Email) == 0 {
		return http.StatusBadRequest, nil, fmt.Errorf("email cannot be empty")
	}

	// GORM ile ekleme
	if err := s.Repo.Create(&customer); err != nil {
		return http.StatusInternalServerError, nil, err
	}

	return http.StatusCreated, &customer, nil
}

func (s *NewCustomerService) findCustomerById(c *gin.Context) (int, *models.Customer, error) {

	// take id
	idParam := c.Param("customerId")

	// fmt.Println("Param : ", idParam)

	// string --> uint
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {

		return http.StatusBadRequest, nil, err
	}

	// repo dan cağır
	customer, err := s.Repo.FindCustomerById(uint(id))
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	return http.StatusOK, customer, nil

}

func (s *NewCustomerService) deleteCustomerById(c *gin.Context) (int, int, error) {

	idParam := c.Param("customerId")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		return http.StatusBadRequest, 0, fmt.Errorf("Invalid ID : %s", idParam)
	}

	fmt.Println("repoya gidiyorum")
	e, err := s.Repo.DeleteCustomerById(uint(id))
	if err != nil {

		return http.StatusBadRequest, 0, fmt.Errorf("%w : %v", err, id)
	}
	// nocontent dönülür anlamak için OK dönüyorum
	return http.StatusOK, e, nil
}

func (s *NewCustomerService) updateCustomerById(c *gin.Context) (int, *models.Customer, error) {

	idParam := c.Param("customerId")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		// deneme
		return http.StatusBadRequest, nil, fmt.Errorf("Invalid ID : %s", idParam)
	}

	var updatedCustomer models.Customer
	if err := c.ShouldBindJSON(&updatedCustomer); err != nil {

		return http.StatusBadRequest, nil, err
	}

	fmt.Println("repoya gidiyorum")

	customer, err := s.Repo.UpdateCustomerById(uint(id), &updatedCustomer)
	if err != nil {

		return http.StatusInternalServerError, nil, err
	}

	return http.StatusOK, customer, nil
}
