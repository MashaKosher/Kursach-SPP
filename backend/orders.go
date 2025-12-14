package main

import (
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type OrderItemDTO struct {
	BookID     int64   `json:"book_id"`
	Title      string  `json:"title"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}

type OrderDTO struct {
	ID              int64                  `json:"id"`
	OrderNumber     string                 `json:"order_number"`
	TotalAmount     float64                `json:"total_amount"`
	Status          string                 `json:"status"`
	ShippingAddress map[string]interface{} `json:"shipping_address"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
	Items           []OrderItemDTO         `json:"items"`
}

type OrderSummaryDTO struct {
	ID          int64   `json:"id"`
	OrderNumber string  `json:"order_number"`
	TotalAmount float64 `json:"total_amount"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type CreateOrderRequest struct {
	ShippingAddress map[string]interface{} `json:"shipping_address"`
}

// POST /api/v1/orders – создание нового заказа из корзины.
func handleCreateOrder(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.ShippingAddress == nil || len(req.ShippingAddress) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "shipping_address is required",
		})
	}

	ctx := c.Context()

	// Читаем корзину пользователя (id, book_id, quantity, price).
	rows, err := db.Query(
		ctx,
		`SELECT 
            ci.book_id,
            ci.quantity,
            COALESCE(b.price::float8, 0) AS unit_price,
            b.title
         FROM cart_items ci
         JOIN books b ON ci.book_id = b.id
         WHERE ci.user_id = $1`,
		userID,
	)
	if err != nil {
		log.Printf("failed to query cart for order: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to read cart",
		})
	}
	defer rows.Close()

	var (
		cartItems   []OrderItemDTO
		totalAmount float64
	)

	for rows.Next() {
		var it OrderItemDTO
		if err := rows.Scan(&it.BookID, &it.Quantity, &it.UnitPrice, &it.Title); err != nil {
			log.Printf("failed to scan cart item for order: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read cart",
			})
		}
		if it.Quantity <= 0 || it.UnitPrice <= 0 {
			continue
		}
		it.TotalPrice = it.UnitPrice * float64(it.Quantity)
		totalAmount += it.TotalPrice
		cartItems = append(cartItems, it)
	}

	if len(cartItems) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cart is empty",
		})
	}

	if totalAmount <= 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "invalid cart total",
		})
	}

	shippingJSON, err := json.Marshal(req.ShippingAddress)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid shipping_address",
		})
	}

	// Генерируем простой номер заказа.
	now := time.Now()
	orderNumber := "ORD-" + strconv.FormatInt(int64(userID), 10) + "-" + strconv.FormatInt(now.Unix(), 10)

	var (
		orderID      int64
		status       string
		createdAt    time.Time
		updatedAt    time.Time
	)

	// Создаём заказ.
	if err := db.QueryRow(
		ctx,
		`INSERT INTO orders (user_id, order_number, total_amount, status, shipping_address)
         VALUES ($1, $2, $3, 'pending', $4)
         RETURNING id, status, created_at, updated_at`,
		userID,
		orderNumber,
		totalAmount,
		shippingJSON,
	).Scan(
		&orderID,
		&status,
		&createdAt,
		&updatedAt,
	); err != nil {
		log.Printf("failed to insert order: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create order",
		})
	}

	// Создаём позиции заказа.
	for _, it := range cartItems {
		if _, err := db.Exec(
			ctx,
			`INSERT INTO order_items (order_id, book_id, quantity, unit_price, total_price)
             VALUES ($1, $2, $3, $4, $5)`,
			orderID,
			it.BookID,
			it.Quantity,
			it.UnitPrice,
			it.TotalPrice,
		); err != nil {
			log.Printf("failed to insert order item: %v", err)
			// В простом учебном варианте не откатываем заказ, а просто логируем.
		}
	}

	// Очищаем корзину пользователя.
	if _, err := db.Exec(ctx, `DELETE FROM cart_items WHERE user_id = $1`, userID); err != nil {
		log.Printf("failed to clear cart after order: %v", err)
	}

	var addr map[string]interface{}
	if err := json.Unmarshal(shippingJSON, &addr); err != nil {
		addr = map[string]interface{}{}
	}

	return c.Status(fiber.StatusCreated).JSON(OrderDTO{
		ID:              orderID,
		OrderNumber:     orderNumber,
		TotalAmount:     totalAmount,
		Status:          status,
		ShippingAddress: addr,
		CreatedAt:       createdAt.Format(time.RFC3339),
		UpdatedAt:       updatedAt.Format(time.RFC3339),
		Items:           cartItems,
	})
}

// GET /api/v1/orders – история заказов пользователя (с пагинацией).
func handleListOrders(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	limit, offset, page, pageSize, _ := parsePagination(c)
	ctx := c.Context()

	var total int64
	if err := db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM orders WHERE user_id = $1`,
		userID,
	).Scan(&total); err != nil {
		log.Printf("failed to count orders: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count orders",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, order_number, COALESCE(total_amount::float8, 0), status, created_at, updated_at
         FROM orders
         WHERE user_id = $1
         ORDER BY created_at DESC, id DESC
         LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to query orders: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query orders",
		})
	}
	defer rows.Close()

	var items []OrderSummaryDTO
	for rows.Next() {
		var (
			o   OrderSummaryDTO
			ct  time.Time
			ut  time.Time
		)
		if err := rows.Scan(
			&o.ID,
			&o.OrderNumber,
			&o.TotalAmount,
			&o.Status,
			&ct,
			&ut,
		); err != nil {
			log.Printf("failed to scan order: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read orders",
			})
		}
		o.CreatedAt = ct.Format(time.RFC3339)
		o.UpdatedAt = ut.Format(time.RFC3339)
		items = append(items, o)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(struct {
		Items      []OrderSummaryDTO `json:"items"`
		Total      int64             `json:"total"`
		Page       int               `json:"page"`
		PageSize   int               `json:"page_size"`
		TotalPages int               `json:"total_pages"`
	}{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GET /api/v1/orders/:id – детальная информация о заказе.
func handleGetOrderByID(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	idStr := c.Params("id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || orderID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid order id",
		})
	}

	ctx := c.Context()

	var (
		orderNumber string
		totalAmount float64
		status      string
		shippingRaw []byte
		createdAt   time.Time
		updatedAt   time.Time
		ownerID     int64
	)

	if err := db.QueryRow(
		ctx,
		`SELECT user_id, order_number, COALESCE(total_amount::float8, 0), status, shipping_address, created_at, updated_at
         FROM orders
         WHERE id = $1`,
		orderID,
	).Scan(
		&ownerID,
		&orderNumber,
		&totalAmount,
		&status,
		&shippingRaw,
		&createdAt,
		&updatedAt,
	); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "order not found",
		})
	}

	if ownerID != int64(userID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you can view only your own orders",
		})
	}

	var addr map[string]interface{}
	if err := json.Unmarshal(shippingRaw, &addr); err != nil {
		addr = map[string]interface{}{}
	}

	// Позиции заказа.
	rows, err := db.Query(
		ctx,
		`SELECT 
            oi.book_id,
            b.title,
            oi.quantity,
            COALESCE(oi.unit_price::float8, 0),
            COALESCE(oi.total_price::float8, 0)
         FROM order_items oi
         JOIN books b ON oi.book_id = b.id
         WHERE oi.order_id = $1`,
		orderID,
	)
	if err != nil {
		log.Printf("failed to query order items: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query order items",
		})
	}
	defer rows.Close()

	var items []OrderItemDTO
	for rows.Next() {
		var it OrderItemDTO
		if err := rows.Scan(
			&it.BookID,
			&it.Title,
			&it.Quantity,
			&it.UnitPrice,
			&it.TotalPrice,
		); err != nil {
			log.Printf("failed to scan order item: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read order items",
			})
		}
		items = append(items, it)
	}

	return c.JSON(OrderDTO{
		ID:              orderID,
		OrderNumber:     orderNumber,
		TotalAmount:     totalAmount,
		Status:          status,
		ShippingAddress: addr,
		CreatedAt:       createdAt.Format(time.RFC3339),
		UpdatedAt:       updatedAt.Format(time.RFC3339),
		Items:           items,
	})
}

// PUT /api/v1/orders/:id/cancel – отмена заказа (только свой, если не доставлен/отменён).
func handleCancelOrder(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	idStr := c.Params("id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || orderID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid order id",
		})
	}

	ctx := c.Context()

	var (
		ownerID int64
		status  string
	)

	if err := db.QueryRow(
		ctx,
		`SELECT user_id, status FROM orders WHERE id = $1`,
		orderID,
	).Scan(&ownerID, &status); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "order not found",
		})
	}

	if ownerID != int64(userID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you can cancel only your own orders",
		})
	}

	if status == "delivered" || status == "cancelled" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "order cannot be cancelled in current status",
		})
	}

	var (
		newStatus string
		updatedAt time.Time
	)

	if err := db.QueryRow(
		ctx,
		`UPDATE orders
         SET status = 'cancelled',
             updated_at = NOW()
         WHERE id = $1
         RETURNING status, updated_at`,
		orderID,
	).Scan(&newStatus, &updatedAt); err != nil {
		log.Printf("failed to cancel order: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to cancel order",
		})
	}

	return c.JSON(fiber.Map{
		"id":         orderID,
		"status":     newStatus,
		"updated_at": updatedAt.Format(time.RFC3339),
	})
}

// GET /api/v1/orders/:id/tracking – информация об отслеживании заказа.
func handleGetOrderTracking(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	idStr := c.Params("id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || orderID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid order id",
		})
	}

	ctx := c.Context()

	var (
		ownerID     int64
		orderNumber string
		status      string
		createdAt   time.Time
		updatedAt   time.Time
	)

	if err := db.QueryRow(
		ctx,
		`SELECT user_id, order_number, status, created_at, updated_at
         FROM orders
         WHERE id = $1`,
		orderID,
	).Scan(
		&ownerID,
		&orderNumber,
		&status,
		&createdAt,
		&updatedAt,
	); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "order not found",
		})
	}

	if ownerID != int64(userID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you can track only your own orders",
		})
	}

	return c.JSON(fiber.Map{
		"id":           orderID,
		"order_number": orderNumber,
		"status":       status,
		"created_at":   createdAt.Format(time.RFC3339),
		"updated_at":   updatedAt.Format(time.RFC3339),
	})
}


