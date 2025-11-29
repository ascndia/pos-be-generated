package main

import (
    "github.com/gofiber/fiber/v2"
    "yourapp/handlers"
)

func SetupRoutes(app *fiber.App) {
    app.Post("/auth/login", handlers.Login)
    handlers.RegisterBranchesRoutes(app)
    app.Get("/dashboard", handlers.GetDashboard)
    handlers.RegisterInventory_logsRoutes(app)
    handlers.RegisterItemsRoutes(app)
    handlers.RegisterOrdersRoutes(app)
    handlers.RegisterPaymentsRoutes(app)
    handlers.RegisterUsersRoutes(app)
}