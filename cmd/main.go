package main

import (
	"github.com/gofiber/fiber/v3"
)

type Data struct {
	Str string
}

func main() {
	app := fiber.New()
	var data []Data

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"data": data,
		})
	})

	app.Post("/", func(c fiber.Ctx) error {
		var str Data

		if err := c.Bind().Body(&str); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		data = append(data, str)

		return nil
	})

	app.Put("/", func(c fiber.Ctx) error {
		return nil
	})

	app.Delete("/", func(c fiber.Ctx) error {

		return nil
	})

	app.Listen(":3000")
}
