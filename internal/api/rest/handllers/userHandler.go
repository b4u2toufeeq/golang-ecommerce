package handllers

import (
	"go-ecommerce-app/internal/api/rest"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	//SVC userService
}

func SetupUserRoutes(rh *rest.RestHandler) {
	app := rh.App

	//crate an instance of user service & inject to handler
	handler := UserHandler{}

	//public endpoints
	app.Post("/register", handler.Register)
	app.Post("/login", handler.Login)
	//private endpoint
	app.Get("/verify", handler.GetVerificationCode)
	app.Post("/verify", handler.verify)
	app.Post("/profile", handler.CreateProfile)
	app.Get("/profile", handler.GetProfile)
	app.Post("/cart", handler.AddToCart)
	app.Get("/cart", handler.GetCart)
	app.Get("/order", handler.GetOrders)
	app.Get("/Order/:id", handler.GetOrder)
	app.Post("/become-seller", handler.BecomeSeller)
}

func (h *UserHandler) Register(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "register",
	})
}

func (h *UserHandler) Login(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Login Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) GetVerificationCode(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "GetVerificationCode  Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) verify(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Login Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) CreateProfile(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "CreateProfile Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) GetProfile(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "GetProfile Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) AddToCart(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "AddToCart Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) GetCart(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "GetCart Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) GetOrders(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "GetOrders all  Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) GetOrder(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "GetOrder Id Succesfully Alhamdulillah",
	})
}

func (h *UserHandler) BecomeSeller(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "BecomeSeller Succesfully Alhamdulillah",
	})
}
