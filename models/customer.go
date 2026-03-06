package models

type Customer struct {
	ID      uint   `gorm:"primaryKey" json:"id"` // gnom otomatik id olusturuyor
	Name    string `json:"name,omitempty"`
	Email   string `json:"email"`
	Address string `json:"address,omitempty"`
}
