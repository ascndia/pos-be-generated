package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterInventory_logsRoutes(app *fiber.App) {
    app.Post("/inventory/logs", CreateInventory_logs)
}
func CreateInventory_logs(c *fiber.Ctx) error {
    var item models.Inventory_logs
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
