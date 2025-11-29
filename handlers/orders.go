package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterOrdersRoutes(app *fiber.App) {
    app.Post("/orders", CreateOrders)
    app.Get("/orders", GetOrdersList)
    app.Put("/orders/:id", UpdateOrders)
}
func GetOrdersList(c *fiber.Ctx) error {
    var items []models.Orders
    query := DB.Model(&models.Orders{})
    if err := query.Find(&items).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(items)
}
func CreateOrders(c *fiber.Ctx) error {
    var item models.Orders
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
func UpdateOrders(c *fiber.Ctx) error {
    id := c.Params("id")
    var item models.Orders
    if err := DB.First(&item, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Not found"})
    }
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Save(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(item)
}
