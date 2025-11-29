package models

import "time"
type Order_items struct {
    Item_id uint `json:"item_id" gorm:"column:item_id"`
    Quantity int `json:"quantity" gorm:"column:quantity"`
    Unit_price float64 `json:"unit_price" gorm:"column:unit_price"`
}


type Orders struct {
    Branch_id uint `json:"branch_id" gorm:"column:branch_id"`
    Created_at time.Time `json:"created_at" gorm:"column:created_at"`
    Customer_name string `json:"customer_name" gorm:"column:customer_name"`
    Id uint `json:"id" gorm:"column:id"`
    Status string `json:"status" gorm:"column:status"`
    Table_number string `json:"table_number" gorm:"column:table_number"`
    Total float64 `json:"total" gorm:"column:total"`
    Updated_at time.Time `json:"updated_at" gorm:"column:updated_at"`
}
