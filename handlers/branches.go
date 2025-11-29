package handlers

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/models"
)


func RegisterBranchesRoutes(app *fiber.App) {
    app.Post("/branches", CreateBranches)
    app.Delete("/branches/:id", DeleteBranches)
    app.Get("/branches", GetBranchesList)
    app.Put("/branches/:id", UpdateBranches)
}
func GetBranchesList(c *fiber.Ctx) error {
    var items []models.Branches
    query := DB.Model(&models.Branches{})
    if err := query.Find(&items).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(items)
}
func CreateBranches(c *fiber.Ctx) error {
    var item models.Branches
    if err := c.BodyParser(&item); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    if err := DB.Create(&item).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(item)
}
func UpdateBranches(c *fiber.Ctx) error {
    id := c.Params("id")
    var item models.Branches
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
func DeleteBranches(c *fiber.Ctx) error {
    id := c.Params("id")
    if err := DB.Delete(&models.Branches{}, id).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.SendStatus(204)
}
