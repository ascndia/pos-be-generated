package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterPaymentsRoutes(app *fiber.App) {
    app.Post("/payments", CreatePayments)
}
func CreatePayments(c *fiber.Ctx) error {
    var item models.Payments
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
