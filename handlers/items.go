package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterItemsRoutes(app *fiber.App) {
    app.Post("/items", CreateItems)
    app.Delete("/items/:id", DeleteItems)
    app.Get("/items", GetItemsList)
    app.Put("/items/:id", UpdateItems)
}
func GetItemsList(c *fiber.Ctx) error {
    var items []models.Items
    query := DB.Model(&models.Items{})
    if err := query.Find(&items).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(items)
}
func CreateItems(c *fiber.Ctx) error {
    var item models.Items
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
func UpdateItems(c *fiber.Ctx) error {
    id := c.Params("id")
    var item models.Items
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
func DeleteItems(c *fiber.Ctx) error {
    id := c.Params("id")
    if err := DB.Delete(&models.Items{}, id).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.SendStatus(204)
}
