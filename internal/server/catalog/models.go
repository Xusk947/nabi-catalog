package catalog

import (
	"time"

	"github.com/google/uuid"
)

// CreateProductRequest represents the request body for creating a product
type CreateProductRequest struct {
	ShopID      uuid.UUID              `json:"shop_id" validate:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	UserID      uuid.UUID              `json:"-"` // Extracted from JWT
	Title       string                 `json:"title" validate:"required" example:"iPhone 15 Pro"`
	Description *string                `json:"description" example:"The latest iPhone"`
	Status      string                 `json:"status" validate:"required,oneof=draft active archived" example:"active"`
	Options     []CreateOptionRequest  `json:"options" validate:"dive"`
	Variants    []CreateVariantRequest `json:"variants" validate:"dive"`
	Images      []CreateImageRequest   `json:"images" validate:"dive"`
}

// CreateOptionRequest represents a product option (e.g., Color, Size)
type CreateOptionRequest struct {
	Name     string   `json:"name" validate:"required" example:"Color"`
	Values   []string `json:"values" validate:"required,min=1" example:"Black,White,Blue"`
	Position int      `json:"position" example:"1"`
}

// CreateVariantRequest represents a product variant
type CreateVariantRequest struct {
	Title             string        `json:"title" validate:"required" example:"iPhone 15 Pro - Black - 256GB"`
	SKU               *string       `json:"sku" example:"IPH15P-BLK-256"`
	Barcode           *string       `json:"barcode" example:"194253702432"`
	Price             float64       `json:"price" validate:"gte=0" example:"999.99"`
	CompareAtPrice    *float64      `json:"compare_at_price" validate:"omitempty,gte=0" example:"1099.99"`
	CostPrice         *float64      `json:"cost_price" validate:"omitempty,gte=0" example:"600.00"`
	InventoryQuantity int           `json:"inventory_quantity" validate:"gte=0" example:"50"`
	Weight            *float64      `json:"weight" validate:"omitempty,gte=0" example:"0.187"`
	WeightUnit        *string       `json:"weight_unit" example:"kg"`
	RequiresShipping  bool          `json:"requires_shipping" example:"true"`
	IsTaxable         bool          `json:"is_taxable" example:"true"`
	Position          int           `json:"position" example:"1"`
	OptionMatches     []OptionMatch `json:"option_matches" validate:"dive"` // Maps option name to value
}

// OptionMatch maps an option name to a specific value for a variant
type OptionMatch struct {
	OptionName string `json:"option_name" validate:"required" example:"Color"`
	Value      string `json:"value" validate:"required" example:"Black"`
}

// CreateImageRequest represents a product image
type CreateImageRequest struct {
	Src      string  `json:"src" validate:"required,url" example:"https://example.com/image.jpg"`
	Alt      *string `json:"alt" example:"iPhone 15 Pro Black"`
	Position int     `json:"position" example:"1"`
	// VariantIndex is an optional index in the Variants array to link this image to a specific new variant
	VariantIndex *int `json:"variant_index" validate:"omitempty,gte=0" example:"0"`
}

// UpdateProductRequest represents the request body for updating a product
type UpdateProductRequest struct {
	Title       *string `json:"title" example:"iPhone 15 Pro Max"`
	Description *string `json:"description" example:"The updated description"`
	Status      *string `json:"status" validate:"omitempty,oneof=draft active archived" example:"active"`
}

// ProductResponse represents the response body for a product
type ProductResponse struct {
	ID          uuid.UUID         `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	ShopID      uuid.UUID         `json:"shop_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	UserID      uuid.UUID         `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440002"`
	Title       string            `json:"title" example:"iPhone 15 Pro"`
	Description *string           `json:"description" example:"The latest iPhone"`
	Status      string            `json:"status" example:"active"`
	CreatedAt   time.Time         `json:"created_at" example:"2024-01-09T12:00:00Z"`
	UpdatedAt   time.Time         `json:"updated_at" example:"2024-01-09T12:00:00Z"`
	Options     []OptionResponse  `json:"options"`
	Variants    []VariantResponse `json:"variants"`
	Images      []ImageResponse   `json:"images"`
}

type OptionResponse struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Position int             `json:"position"`
	Values   []ValueResponse `json:"values"`
}

type ValueResponse struct {
	ID       uuid.UUID `json:"id"`
	Value    string    `json:"value"`
	Position int       `json:"position"`
}

type VariantResponse struct {
	ID                uuid.UUID               `json:"id"`
	Title             string                  `json:"title"`
	SKU               *string                 `json:"sku"`
	Barcode           *string                 `json:"barcode"`
	Price             float64                 `json:"price"`
	CompareAtPrice    *float64                `json:"compare_at_price"`
	CostPrice         *float64                `json:"cost_price"`
	InventoryQuantity int                     `json:"inventory_quantity"`
	Weight            *float64                `json:"weight"`
	WeightUnit        *string                 `json:"weight_unit"`
	RequiresShipping  bool                    `json:"requires_shipping"`
	IsTaxable         bool                    `json:"is_taxable"`
	Position          int                     `json:"position"`
	OptionValues      []VariantOptionResponse `json:"option_values"`
}

type VariantOptionResponse struct {
	OptionID   uuid.UUID `json:"option_id"`
	OptionName string    `json:"option_name"`
	ValueID    uuid.UUID `json:"value_id"`
	Value      string    `json:"value"`
}

type ImageResponse struct {
	ID        uuid.UUID  `json:"id"`
	VariantID *uuid.UUID `json:"variant_id"`
	Src       string     `json:"src"`
	Alt       *string    `json:"alt"`
	Position  int        `json:"position"`
}

