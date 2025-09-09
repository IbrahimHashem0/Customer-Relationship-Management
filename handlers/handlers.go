package handlers

import (
	"github.com/IbrahimHashem0/Customer-Relationship-Management/database"
	"github.com/IbrahimHashem0/Customer-Relationship-Management/lead"
	"github.com/gofiber/fiber/v2"
)

func GetLeads(c *fiber.Ctx) error {
	var leads []lead.Lead
	database.DBConn.Find(&leads)
	return c.JSON(leads)
}

func GetLead(c *fiber.Ctx) error {
	id := c.Params("id")
	var l lead.Lead
	database.DBConn.First(&l, id)
	return c.JSON(l)
}

func NewLead(c *fiber.Ctx) error {
	l := new(lead.Lead)
	if err := c.BodyParser(l); err != nil {
		return c.Status(400).SendString(err.Error())
	}
	database.DBConn.Create(&l)
	return c.JSON(l)
}

func DeleteLead(c *fiber.Ctx) error {
	id := c.Params("id")
	var l lead.Lead
	database.DBConn.Delete(&l, id)
	return c.SendString("Lead deleted successfully")
}
