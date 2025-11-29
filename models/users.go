package models

import "time"

type Users struct {
    Active bool `json:"active" gorm:"column:active"`
    Branch_id uint `json:"branch_id" gorm:"column:branch_id"`
    Created_at time.Time `json:"created_at" gorm:"column:created_at"`
    Email string `json:"email" gorm:"column:email"`
    Id uint `json:"id" gorm:"column:id"`
    Password_hash string `json:"password_hash" gorm:"column:password_hash"`
    Roles []string `json:"roles" gorm:"type:json"`
    Updated_at time.Time `json:"updated_at" gorm:"column:updated_at"`
    Username string `json:"username" gorm:"column:username"`
}
