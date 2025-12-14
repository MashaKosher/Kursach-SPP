package main

import (
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type CartItemDTO struct {
	ID        int64   `json:"id"`
	BookID    int64   `json:"book_id"`
	Title     string  `json:"title"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
	AddedAt   string  `json:"added_at"`
	Subtotal  float64 `json:"subtotal"`
	IsInStock bool    `json:"is_in_stock"`
}

type CartResponse struct {
	Items       []CartItemDTO `json:"items"`
	TotalAmount float64       `json:"total_amount"`
	TotalItems  int           `json:"total_items"`
}

// GET /api/v1/cart – получение содержимого корзины текущего пользователя.
func handleGetCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	ctx := c.Context()

	rows, err := db.Query(
		ctx,
		`SELECT 
            ci.id,
            ci.book_id,
            b.title,
            COALESCE(b.price::float8, 0),
            ci.quantity,
            ci.added_at,
            COALESCE(b.stock_quantity, 0) > 0 AS in_stock
         FROM cart_items ci
         JOIN books b ON ci.book_id = b.id
         WHERE ci.user_id = $1
         ORDER BY ci.added_at DESC, ci.id DESC`,
		userID,
	)
	if err != nil {
		log.Printf("failed to query cart: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query cart",
		})
	}
	defer rows.Close()

	var (
		items       []CartItemDTO
		totalAmount float64
		totalItems  int
	)

	for rows.Next() {
		var (
			item CartItemDTO
			ts   time.Time
		)
		if err := rows.Scan(
			&item.ID,
			&item.BookID,
			&item.Title,
			&item.Price,
			&item.Quantity,
			&ts,
			&item.IsInStock,
		); err != nil {
			log.Printf("failed to scan cart item: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read cart",
			})
		}
		item.AddedAt = ts.Format(time.RFC3339)
		item.Subtotal = item.Price * float64(item.Quantity)

		totalAmount += item.Subtotal
		totalItems += item.Quantity

		items = append(items, item)
	}

	return c.JSON(CartResponse{
		Items:       items,
		TotalAmount: totalAmount,
		TotalItems:  totalItems,
	})
}

type addCartItemRequest struct {
	BookID   int64 `json:"book_id"`
	Quantity int   `json:"quantity"`
}

// POST /api/v1/cart/items – добавление товара в корзину.
func handleAddCartItem(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req addCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.BookID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "book_id is required",
		})
	}

	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	ctx := c.Context()

	// Проверяем, что книга существует.
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM books WHERE id = $1)", req.BookID).Scan(&exists); err != nil || !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "book not found",
		})
	}

	var (
		item CartItemDTO
		ts   time.Time
	)

	// Вставляем или увеличиваем количество, если позиция уже есть.
	if err := db.QueryRow(
		ctx,
		`INSERT INTO cart_items (user_id, book_id, quantity)
         VALUES ($1, $2, $3)
         ON CONFLICT (user_id, book_id) DO UPDATE
         SET quantity = cart_items.quantity + EXCLUDED.quantity
         RETURNING 
            id,
            book_id,
            quantity,
            added_at`,
		userID,
		req.BookID,
		req.Quantity,
	).Scan(
		&item.ID,
		&item.BookID,
		&item.Quantity,
		&ts,
	); err != nil {
		log.Printf("failed to upsert cart item: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to add to cart",
		})
	}

	item.AddedAt = ts.Format(time.RFC3339)

	// Подтягиваем краткую информацию о книге.
	if err := db.QueryRow(
		ctx,
		`SELECT title, COALESCE(price::float8, 0), COALESCE(stock_quantity, 0) > 0
         FROM books
         WHERE id = $1`,
		item.BookID,
	).Scan(
		&item.Title,
		&item.Price,
		&item.IsInStock,
	); err != nil {
		log.Printf("failed to load book for cart item: %v", err)
	}

	item.Subtotal = item.Price * float64(item.Quantity)

	return c.Status(fiber.StatusCreated).JSON(item)
}

type updateCartItemRequest struct {
	Quantity int `json:"quantity"`
}

// PUT /api/v1/cart/items/:id – обновление количества товара.
func handleUpdateCartItem(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	idStr := c.Params("id")
	itemID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || itemID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid cart item id",
		})
	}

	var req updateCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Quantity <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "quantity must be greater than 0",
		})
	}

	ctx := c.Context()

	var (
		item CartItemDTO
		ts   time.Time
	)

	if err := db.QueryRow(
		ctx,
		`UPDATE cart_items
         SET quantity = $1
         WHERE id = $2 AND user_id = $3
         RETURNING book_id, quantity, added_at`,
		req.Quantity,
		itemID,
		userID,
	).Scan(
		&item.BookID,
		&item.Quantity,
		&ts,
	); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "cart item not found",
		})
	}

	item.ID = itemID
	item.AddedAt = ts.Format(time.RFC3339)

	// Подтягиваем информацию о книге.
	if err := db.QueryRow(
		ctx,
		`SELECT title, COALESCE(price::float8, 0), COALESCE(stock_quantity, 0) > 0
         FROM books
         WHERE id = $1`,
		item.BookID,
	).Scan(
		&item.Title,
		&item.Price,
		&item.IsInStock,
	); err != nil {
		log.Printf("failed to load book for cart item: %v", err)
	}

	item.Subtotal = item.Price * float64(item.Quantity)

	return c.JSON(item)
}

// DELETE /api/v1/cart/items/:id – удаление товара из корзины.
func handleDeleteCartItem(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	idStr := c.Params("id")
	itemID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || itemID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid cart item id",
		})
	}

	ctx := c.Context()

	res, err := db.Exec(
		ctx,
		`DELETE FROM cart_items
         WHERE id = $1 AND user_id = $2`,
		itemID,
		userID,
	)
	if err != nil {
		log.Printf("failed to delete cart item: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete cart item",
		})
	}

	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "cart item not found",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// DELETE /api/v1/cart/clear – очистка корзины.
func handleClearCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	ctx := c.Context()

	if _, err := db.Exec(
		ctx,
		`DELETE FROM cart_items WHERE user_id = $1`,
		userID,
	); err != nil {
		log.Printf("failed to clear cart: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to clear cart",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}


