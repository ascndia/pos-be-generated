package models

import "time"

type Inventory_logs struct {
    Branch_id uint `json:"branch_id" gorm:"column:branch_id"`
    Created_at time.Time `json:"created_at" gorm:"column:created_at"`
    Delta int `json:"delta" gorm:"column:delta"`
    Id uint `json:"id" gorm:"column:id"`
    Item_id uint `json:"item_id" gorm:"column:item_id"`
    Reason string `json:"reason" gorm:"column:reason"`
}
