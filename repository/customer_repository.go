package repository

import (
	"customer-service/db"
	"customer-service/models"
	"errors"
	"fmt"
)

// @Repository bean i oalrak düşünebilirsin
type CustomerRepo struct {
	DB *db.PostgresDB
}

// repo olusturu ve db yi içine bağlar  amac
// @Autowired
// CustomerRepository repository
func NewCustomerRepo(db *db.PostgresDB) *CustomerRepo {
	return &CustomerRepo{
		DB: db,
	}
}

func (r *CustomerRepo) Create(customer *models.Customer) error {
	return r.DB.DB.Table("gocustomer.customers").Create(customer).Error
}

func (r *CustomerRepo) FindCustomerById(id uint) (*models.Customer, error) {

	var customer models.Customer

	err := r.DB.DB.
		Table("gocustomer.customers").
		First(&customer, id).Error

	if err != nil {

		return nil, err
	}

	return &customer, nil
}

func (r *CustomerRepo) DeleteCustomerById(id uint) (int, error) {

	result := r.DB.DB.Delete(&models.Customer{}, id)

	if result.Error != nil {

		return 0, result.Error
	}

	if result.RowsAffected == 0 {
		fmt.Println("repodayım bulamadım kullanıcı")
		return 0, errors.New("User not found")
	}

	return 1, nil

}

func (r *CustomerRepo) UpdateCustomerById(id uint, customer *models.Customer) (*models.Customer, error) {

	// pointer empty struct
	existed := &models.Customer{}

	// fill existed find by id
	if err := r.DB.DB.First(existed, id).Error; err != nil {

		return nil, err
	}
	// copy properties
	if err := r.DB.DB.Model(existed).Updates(customer).Error; err != nil {

		return nil, err
	}

	return existed, nil
}
