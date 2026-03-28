package models

import "gorm.io/gorm"

type Tenant struct {
	gorm.Model
	CompanyCode string `gorm:"uniqueIndex;not null" json:"companyCode"`
	ApiUrl      string `gorm:"not null" json:"apiUrl"`
	IsActive    bool   `gorm:"default:true" json:"isActive"`
}
