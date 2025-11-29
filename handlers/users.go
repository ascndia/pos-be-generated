package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterUsersRoutes(app *fiber.App) {
    app.Post("/users", CreateUsers)
    app.Get("/users", GetUsersList)
    app.Put("/users/:id", UpdateUsers)
}
func GetUsersList(c *fiber.Ctx) error {
    var items []models.Users
    query := DB.Model(&models.Users{})
    if err := query.Find(&items).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(items)
}
func CreateUsers(c *fiber.Ctx) error {
    var item models.Users
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
func UpdateUsers(c *fiber.Ctx) error {
    id := c.Params("id")
    var item models.Users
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
