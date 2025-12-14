package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Book represents a simple book entity.
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

// mock data – just to demonstrate how API works
// теперь будем хранить книги в PostgreSQL

// global connection pool
var db *pgxpool.Pool

// global config
var cfg *Config

func initDB(ctx context.Context, cfg *Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}

	poolCfg.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// ping
	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctxPing); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	// ensure tables for catalog and users.
	// ВНИМАНИЕ: в учебном примере мы можем пересоздавать таблицы каталога книг.
	createTableSQL := `
-- Catalog tables
CREATE TABLE IF NOT EXISTS publishers (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS authors (
    id         BIGSERIAL PRIMARY KEY,
    full_name  VARCHAR(255) NOT NULL,
    biography  TEXT
);

CREATE TABLE IF NOT EXISTS genres (
    id        BIGSERIAL PRIMARY KEY,
    name      VARCHAR(100) NOT NULL,
    parent_id BIGINT REFERENCES genres(id),
    path      VARCHAR(500)
);

CREATE TABLE IF NOT EXISTS books (
    id               BIGSERIAL PRIMARY KEY,
    title            VARCHAR(500) NOT NULL,
    isbn             VARCHAR(20) UNIQUE,
    description      TEXT,
    cover_image_url  TEXT,
    price            DECIMAL(10, 2) NOT NULL CHECK (price > 0),
    publication_year INTEGER CHECK (publication_year > 1500),
    page_count       INTEGER CHECK (page_count > 0),
    cover_type       VARCHAR(50),
    publisher_id     BIGINT REFERENCES publishers(id),
    stock_quantity   INTEGER DEFAULT 0 CHECK (stock_quantity >= 0),
    attributes       JSONB,
    created_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    is_available     BOOLEAN DEFAULT true
);

CREATE TABLE IF NOT EXISTS book_authors (
    book_id   BIGINT REFERENCES books(id)   ON DELETE CASCADE,
    author_id BIGINT REFERENCES authors(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, author_id)
);

CREATE TABLE IF NOT EXISTS book_genres (
    book_id  BIGINT REFERENCES books(id)  ON DELETE CASCADE,
    genre_id BIGINT REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, genre_id)
);

-- Users table (auth)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username      VARCHAR(100) UNIQUE NOT NULL,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    first_name    VARCHAR(100) NOT NULL,
    last_name     VARCHAR(100) NOT NULL,
    phone         VARCHAR(20),
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_active     BOOLEAN  DEFAULT true
);

CREATE TABLE IF NOT EXISTS reviews (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT REFERENCES users(id) ON DELETE CASCADE,
    book_id     BIGINT REFERENCES books(id) ON DELETE CASCADE,
    rating      INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment     TEXT,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    is_approved BOOLEAN DEFAULT false
);

CREATE TABLE IF NOT EXISTS cart_items (
    id        BIGSERIAL PRIMARY KEY,
    user_id   BIGINT REFERENCES users(id) ON DELETE CASCADE,
    book_id   BIGINT REFERENCES books(id) ON DELETE CASCADE,
    quantity  INTEGER DEFAULT 1 CHECK (quantity > 0),
    added_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, book_id)
);

CREATE TABLE IF NOT EXISTS orders (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT REFERENCES users(id) ON DELETE CASCADE,
    order_number     VARCHAR(50) UNIQUE NOT NULL,
    total_amount     DECIMAL(10, 2) NOT NULL CHECK (total_amount > 0),
    status           VARCHAR(20) NOT NULL,
    shipping_address JSONB NOT NULL,
    created_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_items (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT REFERENCES orders(id) ON DELETE CASCADE,
    book_id     BIGINT REFERENCES books(id) ON DELETE CASCADE,
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    unit_price  DECIMAL(10, 2) NOT NULL CHECK (unit_price > 0),
    total_price DECIMAL(10, 2) NOT NULL CHECK (total_price > 0)
);`
	if _, err := pool.Exec(ctx, createTableSQL); err != nil {
		pool.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}

	// гарантируем наличие новых столбцов при обновлении схемы
	if _, err := pool.Exec(ctx, `ALTER TABLE books ADD COLUMN IF NOT EXISTS cover_image_url TEXT`); err != nil {
		pool.Close()
		return nil, fmt.Errorf("alter books: %w", err)
	}

	// simple seed – добавим немного данных, если каталог пустой
	var bookCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM books").Scan(&bookCount); err != nil {
		pool.Close()
		return nil, fmt.Errorf("count books: %w", err)
	}

	if bookCount == 0 {
		log.Println("Seeding demo catalog data into PostgreSQL...")

		// В учебных целях жёстко задаём идентификаторы и очищаем каталог.
		seedSQL := `
TRUNCATE TABLE cart_items, reviews, book_authors, book_genres, books, authors, genres, publishers RESTART IDENTITY CASCADE;

-- Publishers
INSERT INTO publishers (id, name, description) VALUES
  (1, 'O''Reilly Media', 'Tech books publisher'),
  (2, 'Addison-Wesley', 'Programming and CS books');

-- Authors
INSERT INTO authors (id, full_name, biography) VALUES
  (1, 'Alan A. A. Donovan', 'Co-author of The Go Programming Language'),
  (2, 'Brian W. Kernighan', 'Computer scientist and co-author of many classic books'),
  (3, 'Robert C. Martin', 'Also known as Uncle Bob, author of Clean Code');

-- Genres
INSERT INTO genres (id, name, parent_id, path) VALUES
  (1, 'Programming', NULL, 'Programming'),
  (2, 'Software Engineering', NULL, 'Software Engineering'),
  (3, 'Go', 1, 'Programming>Go');

-- Books
INSERT INTO books (
    id, title, isbn, description, price, publication_year, page_count,
    cover_type, publisher_id, stock_quantity, attributes, is_available
) VALUES
  (
    1,
    'The Go Programming Language',
    '9780134190440',
    'Classic book about Go programming language.',
    45.99,
    2015,
    400,
    'hardcover',
    2,      -- Addison-Wesley
    10,
    '{"level":"intermediate","language":"en"}'::jsonb,
    true
  ),
  (
    2,
    'Clean Code',
    '9780132350884',
    'A Handbook of Agile Software Craftsmanship.',
    39.99,
    2008,
    464,
    'paperback',
    2,      -- Addison-Wesley (для простоты)
    7,
    '{"level":"all","language":"en"}'::jsonb,
    true
  );

-- Book authors
INSERT INTO book_authors (book_id, author_id) VALUES
  (1, 1), -- Go book: Alan
  (1, 2), -- Go book: Brian
  (2, 3); -- Clean Code: Uncle Bob

-- Book genres
INSERT INTO book_genres (book_id, genre_id) VALUES
  (1, 3), -- Go
  (2, 2); -- Software Engineering
`
		if _, err := pool.Exec(ctx, seedSQL); err != nil {
			pool.Close()
			return nil, fmt.Errorf("seed catalog: %w", err)
		}
	}

	return pool, nil
}

func main() {
	ctx := context.Background()

	var err error

	// 1. Загружаем конфиг из переменных окружения
	cfg, err = LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Инициализируем БД
	db, err = initDB(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()

	app := fiber.New()

	// Глобально включаем CORS без ограничений (любой Origin, стандартные методы)
	app.Use(cors.New())

	// Явно обрабатываем preflight-запросы OPTIONS для любых путей,
	// чтобы браузер не получал 404 перед реальным POST/GET.
	app.Use(func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	})

	// Группа маршрутов с префиксом /api/v1
	api := app.Group("/api/v1")

	// Simple health-check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Catalog routes
	api.Get("/books", handleListBooks)          // с пагинацией
	api.Get("/books/search", handleSearchBooks) // поиск
	api.Get("/books/:id", handleGetBookByID)    // детальная информация
	api.Get("/books/:id/reviews", handleListBookReviews)
	api.Post("/books/:id/reviews", authMiddleware, handleCreateBookReview)

	// Genres & authors
	api.Get("/genres", handleListGenres)
	api.Get("/genres/:id", handleGetGenreByID)

	api.Get("/authors", handleListAuthors)
	api.Get("/authors/:id", handleGetAuthorByID)
	api.Get("/authors/:id/books", handleListAuthorBooks)

	// Review routes (по id отзыва)
	api.Put("/reviews/:id", authMiddleware, handleUpdateReview)
	api.Delete("/reviews/:id", authMiddleware, handleDeleteReview)

	// Orders routes
	orders := api.Group("/orders", authMiddleware)
	orders.Post("/", handleCreateOrder)
	orders.Get("/", handleListOrders)
	orders.Get("/:id", handleGetOrderByID)
	orders.Put("/:id/cancel", handleCancelOrder)
	orders.Get("/:id/tracking", handleGetOrderTracking)

	// Cart routes
	cart := api.Group("/cart", authMiddleware)
	cart.Get("/", handleGetCart)
	cart.Post("/items", handleAddCartItem)
	cart.Put("/items/:id", handleUpdateCartItem)
	cart.Delete("/items/:id", handleDeleteCartItem)
	cart.Delete("/clear", handleClearCart)

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", handleRegister)
	auth.Post("/login", handleLogin)
	auth.Post("/refresh", handleRefresh)
	auth.Post("/logout", handleLogout)
	auth.Get("/me", authMiddleware, handleMe)

	// User profile routes
	users := api.Group("/users", authMiddleware)
	users.Get("/profile", handleGetProfile)
	users.Put("/profile", handleUpdateProfile)
	users.Get("/reviews", handleListUserReviews)

	// Root route – небольшое приветствие
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Bookstore backend demo on Fiber (Go)")
	})

	addr := fmt.Sprintf(":%d", cfg.ServerPort)
	log.Printf("Starting Fiber server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}


