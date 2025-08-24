package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

// Todo Struct
type Todo struct {
	ID        int    `json:"id"`
	Completed bool   `json:"completed"`
	Body      string `json:"body"`
}

func main_old() {
	fmt.Println("Hello, World")
	app := fiber.New()

	// Setup env variables get here
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
	PORT := os.Getenv("PORT")

	// Initialized Todo struct
	todos := []Todo{}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"message": "Hello, World!",
		})
	})

	// get Todos
	app.Get("/api/alltodos", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(todos)
	})

	// Create todo (POST Endpoint)
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &Todo{} // {id:0, completed:false, body:""}
		if err := c.BodyParser(todo); err != nil {
			return err
		}

		if todo.ID == 0 {
			return c.Status(400).JSON(fiber.Map{
				"error": "ID is required",
			})

		}

		if todo.Body == "" {
			return c.Status(400).JSON(fiber.Map{
				"error": "Body is required",
			})
		}

		todos = append(todos, *todo)
		return c.Status(201).JSON(todo)
	})

	// Update a todo (PUT Endpoint)
	app.Put("/api/todos/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid ID",
			})
		}

		todo := &Todo{}
		if err := c.BodyParser(todo); err != nil {
			return err
		}

		// Find the todo by ID
		for i, t := range todos {
			if t.ID == id {
				todos[i] = *todo
				return c.Status(200).JSON(todo)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "Todo not found",
		})
	})

	//delete todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid ID",
			})
		}

		// Find the todo by ID
		for i, t := range todos {
			if t.ID == id {

				// how this works
				// We create a new slice that excludes the todo we want to delete

				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(204).JSON(nil)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "Todo not found",
		})
	})

	log.Fatal(app.Listen(":" + PORT))
}
