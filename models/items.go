package models

import "time"

type Items struct {
    Barcode string `json:"barcode" gorm:"column:barcode"`
    Branch_id uint `json:"branch_id" gorm:"column:branch_id"`
    Category string `json:"category" gorm:"column:category"`
    Created_at time.Time `json:"created_at" gorm:"column:created_at"`
    Id uint `json:"id" gorm:"column:id"`
    Name string `json:"name" gorm:"column:name"`
    Price float64 `json:"price" gorm:"column:price"`
    Stock int `json:"stock" gorm:"column:stock"`
    Updated_at time.Time `json:"updated_at" gorm:"column:updated_at"`
}
