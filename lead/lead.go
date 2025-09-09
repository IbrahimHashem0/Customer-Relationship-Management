package lead

import (
	"Customer-Relationship-Management/database"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New()

type Lead struct {
	gorm.Model
	Name    string `json:"name" validate:"required"`
	Company string `json:"company" validate:"required"`
	Email   string `json:"email" validate:"required,email"`
	Phone   string `json:"phone" validate:"required"`
}

// GET all leads
func GetLeads(c *fiber.Ctx) error {
	var leads []Lead
	if err := database.DBConn.Find(&leads).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch leads"})
	}
	return c.JSON(leads)
}

// GET one lead
func GetLead(c *fiber.Ctx) error {
	id := c.Params("id")
	var l Lead
	if err := database.DBConn.First(&l, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "lead not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch lead"})
	}
	return c.JSON(l)
}

// POST new lead
func NewLead(c *fiber.Ctx) error {
	var l Lead
	if err := c.BodyParser(&l); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := validate.Struct(&l); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := database.DBConn.Create(&l).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create lead"})
	}
	return c.Status(fiber.StatusCreated).JSON(l)
}

// PUT update lead
func UpdateLead(c *fiber.Ctx) error {
	id := c.Params("id")
	var l Lead
	if err := database.DBConn.First(&l, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "lead not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch lead"})
	}

	var updated Lead
	if err := c.BodyParser(&updated); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := validate.Struct(&updated); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	l.Name = updated.Name
	l.Company = updated.Company
	l.Email = updated.Email
	l.Phone = updated.Phone

	if err := database.DBConn.Save(&l).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update lead"})
	}
	return c.JSON(l)
}

// DELETE lead
func DeleteLead(c *fiber.Ctx) error {
	id := c.Params("id")

	var l Lead
	if err := database.DBConn.First(&l, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "lead not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch lead"})
	}

	if err := database.DBConn.Delete(&l).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete lead"})
	}

	return c.JSON(fiber.Map{"message": "lead successfully deleted"})
}
