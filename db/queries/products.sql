-- name: CreateProduct :one
INSERT INTO products (
    shop_id, user_id, title, description, status
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1 LIMIT 1;

-- name: ListProductsByShop :many
SELECT * FROM products 
WHERE shop_id = $1 
ORDER BY created_at DESC 
LIMIT $2 OFFSET $3;

-- name: CountProductsByShop :one
SELECT COUNT(*) FROM products WHERE shop_id = $1;

-- name: UpdateProduct :one
UPDATE products
SET 
    title = COALESCE(sqlc.narg('title'), title),
    description = COALESCE(sqlc.narg('description'), description),
    status = COALESCE(sqlc.narg('status'), status),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteProduct :exec
DELETE FROM products WHERE id = $1;

-- name: CreateProductOption :one
INSERT INTO product_options (
    product_id, name, position
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetProductOptions :many
SELECT * FROM product_options WHERE product_id = $1 ORDER BY position;

-- name: DeleteProductOptionsByProduct :exec
DELETE FROM product_options WHERE product_id = $1;

-- name: CreateProductOptionValue :one
INSERT INTO product_option_values (
    option_id, value, position
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetProductOptionValues :many
SELECT pov.* 
FROM product_option_values pov
JOIN product_options po ON pov.option_id = po.id
WHERE po.product_id = $1
ORDER BY pov.position;

-- name: CreateProductVariant :one
INSERT INTO product_variants (
    product_id, title, sku, barcode, price, compare_at_price, 
    cost_price, inventory_quantity, weight, weight_unit, 
    requires_shipping, is_taxable, position
) VALUES (
    $1, $2, $3, $4, $5, $6, 
    $7, $8, $9, $10, 
    $11, $12, $13
) RETURNING *;

-- name: GetProductVariants :many
SELECT * FROM product_variants WHERE product_id = $1 ORDER BY position;

-- name: CreateVariantOptionValue :exec
INSERT INTO variant_option_values (
    variant_id, option_value_id
) VALUES (
    $1, $2
);

-- name: GetVariantOptionValues :many
SELECT vov.variant_id, vov.option_value_id, pov.value as value_name, po.name as option_name
FROM variant_option_values vov
JOIN product_option_values pov ON vov.option_value_id = pov.id
JOIN product_options po ON pov.option_id = po.id
WHERE po.product_id = $1;

-- name: CreateProductImage :one
INSERT INTO product_images (
    product_id, variant_id, src, alt, position
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetProductImages :many
SELECT * FROM product_images WHERE product_id = $1 ORDER BY position;

-- name: DeleteProductImagesByProduct :exec
DELETE FROM product_images WHERE product_id = $1;

