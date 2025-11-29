package models

import "time"

type Branches struct {
    Created_at time.Time `json:"created_at" gorm:"column:created_at"`
    Id uint `json:"id" gorm:"column:id"`
    Location string `json:"location" gorm:"column:location"`
    Name string `json:"name" gorm:"column:name"`
    Updated_at time.Time `json:"updated_at" gorm:"column:updated_at"`
}
