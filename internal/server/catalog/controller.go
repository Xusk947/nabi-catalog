package catalog

import (
	"nabi-catalog/internal/pkg/jwt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

type IController interface{}

type Controller struct {
	service      IService
	jwtValidator *jwt.JWTValidator
	log          *zap.Logger
}

func NewController(service IService, jwtValidator *jwt.JWTValidator, log *zap.Logger, api fiber.Router) IController {
	c := &Controller{
		service:      service,
		jwtValidator: jwtValidator,
		log:          log,
	}

	group := api.Group("/catalog")
	
	// Swagger
	group.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Public routes
	group.Get("/health", c.getHealth)
	group.Get("/:id", c.getProduct)
	group.Get("/", c.listProducts)

	// Protected routes
	group.Post("/", c.authMiddleware, c.createProduct)
	group.Put("/:id", c.authMiddleware, c.updateProduct)
	group.Delete("/:id", c.authMiddleware, c.deleteProduct)

	return c
}

// authMiddleware extracts and validates JWT token
func (c *Controller) authMiddleware(ctx *fiber.Ctx) error {
	authHeader := ctx.Get("Authorization")
	if authHeader == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Authorization header is required",
		})
	}

	// Extract token (assuming "Bearer <token>" format)
	token := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	}

	// Validate token
	claims, err := c.jwtValidator.ValidateToken(token)
	if err != nil {
		c.log.Error("Token validation failed", zap.Error(err))
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired token",
		})
	}

	// Store user ID in context
	ctx.Locals("userID", uuid.UUID(claims.UserID.Bytes))

	return ctx.Next()
}

// getHealth godoc
// @Summary Get service health
// @Description Get health status of the catalog service
// @Tags catalog
// @Produce json
// @Success 200 {object} map[string]string
// @Router /catalog/health [get]
func (c *Controller) getHealth(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"service": "catalog",
	})
}

// createProduct godoc
// @Summary Create a new product
// @Description Create a new product with options, variants, and images
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductRequest true "Product creation request"
// @Success 201 {object} ProductResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /catalog [post]
func (c *Controller) createProduct(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("userID").(uuid.UUID)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User ID not found in context",
		})
	}

	var req CreateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		c.log.Error("Failed to parse request body", zap.Error(err))
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	req.UserID = userID

	product, err := c.service.CreateProduct(ctx.Context(), req)
	if err != nil {
		c.log.Error("Failed to create product", zap.Error(err))
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal server error",
			"details": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(product)
}

// getProduct godoc
// @Summary Get product by ID
// @Description Get details of a specific product by its ID
// @Tags catalog
// @Produce json
// @Param id path string true "Product ID (UUID)"
// @Success 200 {object} ProductResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /catalog/{id} [get]
func (c *Controller) getProduct(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid product ID",
		})
	}

	product, err := c.service.GetProduct(ctx.Context(), id)
	if err != nil {
		c.log.Error("Failed to get product", zap.Error(err))
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Product not found",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(product)
}

// listProducts godoc
// @Summary List products for a shop
// @Description List products with pagination for a specific shop
// @Tags catalog
// @Produce json
// @Param shop_id query string true "Shop ID (UUID)"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 20)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /catalog [get]
func (c *Controller) listProducts(ctx *fiber.Ctx) error {
	shopIDStr := ctx.Query("shop_id")
	if shopIDStr == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "shop_id is required",
		})
	}

	shopID, err := uuid.Parse(shopIDStr)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid shop_id",
		})
	}

	page := ctx.QueryInt("page", 1)
	limit := ctx.QueryInt("limit", 20)

	products, count, err := c.service.ListProducts(ctx.Context(), shopID, int32(page), int32(limit))
	if err != nil {
		c.log.Error("Failed to list products", zap.Error(err))
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":  products,
		"total": count,
		"page":  page,
		"limit": limit,
	})
}

// updateProduct godoc
// @Summary Update product
// @Description Update details of an existing product
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID (UUID)"
// @Param request body UpdateProductRequest true "Product update request"
// @Success 200 {object} ProductResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /catalog/{id} [put]
func (c *Controller) updateProduct(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid product ID",
		})
	}

	var req UpdateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		c.log.Error("Failed to parse request body", zap.Error(err))
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	product, err := c.service.UpdateProduct(ctx.Context(), id, req)
	if err != nil {
		c.log.Error("Failed to update product", zap.Error(err))
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(product)
}

// deleteProduct godoc
// @Summary Delete product
// @Description Delete an existing product by its ID
// @Tags catalog
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /catalog/{id} [delete]
func (c *Controller) deleteProduct(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid product ID",
		})
	}

	if err := c.service.DeleteProduct(ctx.Context(), id); err != nil {
		c.log.Error("Failed to delete product", zap.Error(err))
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return ctx.Status(fiber.StatusNoContent).Send(nil)
}
