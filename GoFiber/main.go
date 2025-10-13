package main

import (
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	// Todo Mounting
	macro := fiber.New()

	app.Mount("/mount", macro)

	macro.Get("/Hello", func(c *fiber.Ctx) error {
		return c.SendString("Hello from new mounted macro")
	})
	app.Static("/", "./public")
	// app.Get("/", func(c *fiber.Ctx) error {
	// 	return c.SendString("Hello, World!")
	// })
	// app.Get("/:value", func(c *fiber.Ctx) error {
	// 	return c.SendString("value: " + c.Params("value"))
	// })

	// app.Use(func(c *fiber.Ctx) error {
	// 	fmt.Print("middleware run")
	// 	// return c.SendString("ohh reply from middleware")
	// 	return c.Next()
	// })

	// Match request starting with /api
	app.Get("/api", func(c *fiber.Ctx) error {
		fmt.Print("hello")
		return c.Next()
	})
	// data, err := json.MarshalIndent(app.Stack(), "", " ")
	// if err != nil {
	// 	fmt.Print(err)
	// 	return
	// }
	// fmt.Println(string(data)) // fmt.Print(data)  it's return byte so we will convert it into string first then print
	// app.Get("/:name?", func(c *fiber.Ctx) error {
	// 	if c.Params("name") != "" {
	// 		return c.SendString("Hello " + c.Params("name"))
	// 	}
	// 	return c.SendString("Why name is not mention")
	// })

	// app.Use([]string{"/api", "/home"}, func(c *fiber.Ctx) error {
	// 	fmt.Print("yes we met first")
	// 	return c.Next()
	// })
	// app.Get("/api/:name?", func(c *fiber.Ctx) error {
	// 	if c.Params("name") != "" {
	// 		return c.SendString("Hello " + c.Params("name"))
	// 	}
	// 	return c.SendString("Why name is not mention")
	// })
	// app.Get("/stack", func(c *fiber.Ctx) error {
	// 	c.Append("Link", "Test")
	// return c.JSON(c.App().Stack())
	// 	return c.Send(c.BodyRaw())
	// })

	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	var Users []User

	app.Post("/newPost", func(c *fiber.Ctx) error {
		var User User
		err := json.Unmarshal(c.Body(), &User)
		if err != nil {
			fmt.Print(err)
			return c.Status(fiber.StatusBadRequest).SendString("Something went wrong")
		}

		Users = append(Users, User)

		return c.JSON(Users)
	})
	app.Listen(":3000")
}
