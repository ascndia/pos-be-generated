package models

import "time"

type Payments struct {
    Amount float64 `json:"amount" gorm:"column:amount"`
    Id uint `json:"id" gorm:"column:id"`
    Method string `json:"method" gorm:"column:method"`
    Order_id uint `json:"order_id" gorm:"column:order_id"`
    Paid_at time.Time `json:"paid_at" gorm:"column:paid_at"`
}
