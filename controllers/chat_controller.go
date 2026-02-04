package controllers

import (
	"backend/repository"

	"github.com/gofiber/fiber/v2"
)

func GetConversations(c *fiber.Ctx) error {
	conversations, err := repository.GetConversations()
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	return c.JSON(conversations)
}
