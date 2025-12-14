package main

import (
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DTOs для работы с каталогом книг.

type BookListItem struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	IsAvailable bool    `json:"is_available"`
	CoverImage  *string `json:"cover_image_url,omitempty"`
}

type PublisherDTO struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type AuthorDTO struct {
	ID        int64   `json:"id"`
	FullName  string  `json:"full_name"`
	Biography *string `json:"biography,omitempty"`
}

type GenreDTO struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	ParentID *int64  `json:"parent_id,omitempty"`
	Path     *string `json:"path,omitempty"`
}

type BookDetail struct {
	ID               int64                  `json:"id"`
	Title            string                 `json:"title"`
	ISBN             *string                `json:"isbn,omitempty"`
	Description      *string                `json:"description,omitempty"`
	Price            float64                `json:"price"`
	CoverImage       *string                `json:"cover_image_url,omitempty"`
	PublicationYear  *int32                 `json:"publication_year,omitempty"`
	PageCount        *int32                 `json:"page_count,omitempty"`
	CoverType        *string                `json:"cover_type,omitempty"`
	StockQuantity    int32                  `json:"stock_quantity"`
	Attributes       map[string]interface{} `json:"attributes,omitempty"`
	CreatedAt        string                 `json:"created_at"` // ISO8601
	IsAvailable      bool                   `json:"is_available"`
	Publisher        *PublisherDTO          `json:"publisher,omitempty"`
	Authors          []AuthorDTO            `json:"authors"`
	Genres           []GenreDTO             `json:"genres"`
}

type paginatedBooksResponse struct {
	Items      []BookListItem `json:"items"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

type paginatedAuthorsResponse struct {
	Items      []AuthorDTO `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

type ReviewDTO struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	BookID     int64   `json:"book_id"`
	Rating     int     `json:"rating"`
	Comment    *string `json:"comment,omitempty"`
	CreatedAt  string  `json:"created_at"`
	IsApproved bool    `json:"is_approved"`
}

// parsePagination читает page и page_size из query-параметров.
func parsePagination(c *fiber.Ctx) (limit, offset, page, pageSize int, err error) {
	pageStr := c.Query("page", "1")
	sizeStr := c.Query("page_size", "10")

	page, err = strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err = strconv.Atoi(sizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	limit = pageSize
	offset = (page - 1) * pageSize
	return
}

// GET /api/v1/books – список книг с пагинацией.
func handleListBooks(c *fiber.Ctx) error {
	limit, offset, page, pageSize, _ := parsePagination(c)

	ctx := c.Context()

	// Считаем общее количество книг.
	var total int64
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM books").Scan(&total); err != nil {
		log.Printf("failed to count books: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count books",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, title, COALESCE(price::float8, 0), COALESCE(is_available, true), cover_image_url
		 FROM books
		 ORDER BY created_at DESC, id DESC
		 LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to query books: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query books",
		})
	}
	defer rows.Close()

	var items []BookListItem
	for rows.Next() {
		var b BookListItem
		if err := rows.Scan(&b.ID, &b.Title, &b.Price, &b.IsAvailable, &b.CoverImage); err != nil {
			log.Printf("failed to scan book: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read books",
			})
		}
		items = append(items, b)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(paginatedBooksResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GET /api/v1/books/search?q=... – поиск по названию и описанию.
func handleSearchBooks(c *fiber.Ctx) error {
	q := c.Query("q", "")
	if q == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "query parameter 'q' is required",
		})
	}

	limit, offset, page, pageSize, _ := parsePagination(c)
	ctx := c.Context()

	like := "%" + q + "%"

	var total int64
	if err := db.QueryRow(
		ctx,
		`SELECT COUNT(*)
         FROM books
         WHERE title ILIKE $1 OR description ILIKE $1`,
		like,
	).Scan(&total); err != nil {
		log.Printf("failed to count books in search: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count books",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, title, COALESCE(price::float8, 0), COALESCE(is_available, true), cover_image_url
         FROM books
         WHERE title ILIKE $1 OR description ILIKE $1
         ORDER BY created_at DESC, id DESC
         LIMIT $2 OFFSET $3`,
		like,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to search books: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to search books",
		})
	}
	defer rows.Close()

	var items []BookListItem
	for rows.Next() {
		var b BookListItem
		if err := rows.Scan(&b.ID, &b.Title, &b.Price, &b.IsAvailable, &b.CoverImage); err != nil {
			log.Printf("failed to scan book: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read books",
			})
		}
		items = append(items, b)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(paginatedBooksResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GET /api/v1/books/:id – детальная информация о книге.
func handleGetBookByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid book id",
		})
	}

	ctx := c.Context()

	var (
		book                 BookDetail
		isbn                 *string
		description          *string
		publicationYear      *int32
		pageCount            *int32
		coverType            *string
		coverImage           *string
		publisherID          *int64
		publisherName        *string
		publisherDescription *string
		attrsRaw             []byte
		createdAt            time.Time
	)

	// Основная информация о книге + издатель.
	err = db.QueryRow(
		ctx,
		`SELECT 
            b.id,
            b.title,
            b.isbn,
            b.description,
            COALESCE(b.price::float8, 0),
            b.publication_year,
            b.page_count,
            b.cover_type,
            b.cover_image_url,
            b.stock_quantity,
            b.attributes,
            b.created_at,
            COALESCE(b.is_available, true),
            p.id,
            p.name,
            p.description
         FROM books b
         LEFT JOIN publishers p ON b.publisher_id = p.id
         WHERE b.id = $1`,
		id,
	).Scan(
		&book.ID,
		&book.Title,
		&isbn,
		&description,
		&book.Price,
		&publicationYear,
		&pageCount,
		&coverType,
		&coverImage,
		&book.StockQuantity,
		&attrsRaw,
		&createdAt,
		&book.IsAvailable,
		&publisherID,
		&publisherName,
		&publisherDescription,
	)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "book not found",
		})
	}

	book.ISBN = isbn
	book.Description = description
	book.PublicationYear = publicationYear
	book.PageCount = pageCount
	book.CoverType = coverType
	book.CoverImage = coverImage
	book.CreatedAt = createdAt.Format(time.RFC3339)

	if len(attrsRaw) > 0 {
		var attrs map[string]interface{}
		if err := json.Unmarshal(attrsRaw, &attrs); err == nil {
			book.Attributes = attrs
		}
	}

	if publisherID != nil && publisherName != nil {
		book.Publisher = &PublisherDTO{
			ID:          *publisherID,
			Name:        *publisherName,
			Description: publisherDescription,
		}
	}

	// Авторы.
	rowsAuthors, err := db.Query(
		ctx,
		`SELECT a.id, a.full_name, a.biography
         FROM book_authors ba
         JOIN authors a ON ba.author_id = a.id
         WHERE ba.book_id = $1
         ORDER BY a.full_name`,
		id,
	)
	if err != nil {
		log.Printf("failed to query book authors: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load authors",
		})
	}
	defer rowsAuthors.Close()

	for rowsAuthors.Next() {
		var a AuthorDTO
		if err := rowsAuthors.Scan(&a.ID, &a.FullName, &a.Biography); err != nil {
			log.Printf("failed to scan author: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read authors",
			})
		}
		book.Authors = append(book.Authors, a)
	}

	// Жанры.
	rowsGenres, err := db.Query(
		ctx,
		`SELECT g.id, g.name, g.parent_id, g.path
         FROM book_genres bg
         JOIN genres g ON bg.genre_id = g.id
         WHERE bg.book_id = $1
         ORDER BY g.name`,
		id,
	)
	if err != nil {
		log.Printf("failed to query book genres: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load genres",
		})
	}
	defer rowsGenres.Close()

	for rowsGenres.Next() {
		var g GenreDTO
		if err := rowsGenres.Scan(&g.ID, &g.Name, &g.ParentID, &g.Path); err != nil {
			log.Printf("failed to scan genre: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read genres",
			})
		}
		book.Genres = append(book.Genres, g)
	}

	return c.JSON(book)
}

// ---------- Genres ----------

// GET /api/v1/genres – список жанров.
func handleListGenres(c *fiber.Ctx) error {
	ctx := c.Context()

	rows, err := db.Query(
		ctx,
		`SELECT id, name, parent_id, path
         FROM genres
         ORDER BY name`,
	)
	if err != nil {
		log.Printf("failed to query genres: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query genres",
		})
	}
	defer rows.Close()

	var genres []GenreDTO
	for rows.Next() {
		var g GenreDTO
		if err := rows.Scan(&g.ID, &g.Name, &g.ParentID, &g.Path); err != nil {
			log.Printf("failed to scan genre: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read genres",
			})
		}
		genres = append(genres, g)
	}

	return c.JSON(genres)
}

// GET /api/v1/genres/:id – информация о жанре.
func handleGetGenreByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid genre id",
		})
	}

	ctx := c.Context()
	var g GenreDTO
	if err := db.QueryRow(
		ctx,
		`SELECT id, name, parent_id, path FROM genres WHERE id = $1`,
		id,
	).Scan(&g.ID, &g.Name, &g.ParentID, &g.Path); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "genre not found",
		})
	}

	return c.JSON(g)
}

// ---------- Authors ----------

// GET /api/v1/authors – список авторов с пагинацией.
func handleListAuthors(c *fiber.Ctx) error {
	limit, offset, page, pageSize, _ := parsePagination(c)
	ctx := c.Context()

	var total int64
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM authors").Scan(&total); err != nil {
		log.Printf("failed to count authors: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count authors",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, full_name, biography
         FROM authors
         ORDER BY full_name
         LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to query authors: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query authors",
		})
	}
	defer rows.Close()

	var authors []AuthorDTO
	for rows.Next() {
		var a AuthorDTO
		if err := rows.Scan(&a.ID, &a.FullName, &a.Biography); err != nil {
			log.Printf("failed to scan author: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read authors",
			})
		}
		authors = append(authors, a)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(paginatedAuthorsResponse{
		Items:      authors,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GET /api/v1/authors/:id – информация об авторе.
func handleGetAuthorByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid author id",
		})
	}

	ctx := c.Context()
	var a AuthorDTO
	if err := db.QueryRow(
		ctx,
		`SELECT id, full_name, biography FROM authors WHERE id = $1`,
		id,
	).Scan(&a.ID, &a.FullName, &a.Biography); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "author not found",
		})
	}

	return c.JSON(a)
}

// GET /api/v1/authors/:id/books – книги автора (с пагинацией).
func handleListAuthorBooks(c *fiber.Ctx) error {
	idStr := c.Params("id")
	authorID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || authorID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid author id",
		})
	}

	limit, offset, page, pageSize, _ := parsePagination(c)
	ctx := c.Context()

	// Проверяем, что автор существует
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM authors WHERE id = $1)", authorID).Scan(&exists); err != nil || !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "author not found",
		})
	}

	var total int64
	if err := db.QueryRow(
		ctx,
		`SELECT COUNT(*)
         FROM book_authors
         WHERE author_id = $1`,
		authorID,
	).Scan(&total); err != nil {
		log.Printf("failed to count author books: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count books",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT 
            b.id,
            b.title,
            COALESCE(b.price::float8, 0),
            COALESCE(b.is_available, true)
         FROM book_authors ba
         JOIN books b ON ba.book_id = b.id
         WHERE ba.author_id = $1
         ORDER BY b.created_at DESC, b.id DESC
         LIMIT $2 OFFSET $3`,
		authorID,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to query author books: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query books",
		})
	}
	defer rows.Close()

	var items []BookListItem
	for rows.Next() {
		var b BookListItem
		if err := rows.Scan(&b.ID, &b.Title, &b.Price, &b.IsAvailable); err != nil {
			log.Printf("failed to scan book: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read books",
			})
		}
		items = append(items, b)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(paginatedBooksResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// ---------- Reviews ----------

// GET /api/v1/books/:id/reviews – получение отзывов о книге.
func handleListBookReviews(c *fiber.Ctx) error {
	idStr := c.Params("id")
	bookID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || bookID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid book id",
		})
	}

	ctx := c.Context()

	rows, err := db.Query(
		ctx,
		`SELECT id, user_id, book_id, rating, comment, created_at, is_approved
         FROM reviews
         WHERE book_id = $1
         ORDER BY created_at DESC, id DESC`,
		bookID,
	)
	if err != nil {
		log.Printf("failed to query reviews: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query reviews",
		})
	}
	defer rows.Close()

	var reviews []ReviewDTO
	for rows.Next() {
		var (
			r   ReviewDTO
			ts  time.Time
		)
		if err := rows.Scan(
			&r.ID,
			&r.UserID,
			&r.BookID,
			&r.Rating,
			&r.Comment,
			&ts,
			&r.IsApproved,
		); err != nil {
			log.Printf("failed to scan review: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read reviews",
			})
		}
		r.CreatedAt = ts.Format(time.RFC3339)
		reviews = append(reviews, r)
	}

	return c.JSON(reviews)
}

type createReviewRequest struct {
	Rating  int     `json:"rating"`
	Comment *string `json:"comment"`
}

// POST /api/v1/books/:id/reviews – добавление отзыва (только авторизованный пользователь).
func handleCreateBookReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	bookID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || bookID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid book id",
		})
	}

	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req createReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "rating must be between 1 and 5",
		})
	}

	ctx := c.Context()

	// Проверяем, что книга существует.
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM books WHERE id = $1)", bookID).Scan(&exists); err != nil || !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "book not found",
		})
	}

	var (
		r  ReviewDTO
		ts time.Time
	)

	if err := db.QueryRow(
		ctx,
		`INSERT INTO reviews (user_id, book_id, rating, comment)
         VALUES ($1, $2, $3, $4)
         RETURNING id, user_id, book_id, rating, comment, created_at, is_approved`,
		userID,
		bookID,
		req.Rating,
		req.Comment,
	).Scan(
		&r.ID,
		&r.UserID,
		&r.BookID,
		&r.Rating,
		&r.Comment,
		&ts,
		&r.IsApproved,
	); err != nil {
		log.Printf("failed to insert review: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create review",
		})
	}

	r.CreatedAt = ts.Format(time.RFC3339)

	return c.Status(fiber.StatusCreated).JSON(r)
}

// PUT /api/v1/reviews/:id – обновление отзыва (только автор).
func handleUpdateReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	reviewID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || reviewID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid review id",
		})
	}

	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req createReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "rating must be between 1 and 5",
		})
	}

	ctx := c.Context()

	// Проверяем, что отзыв принадлежит текущему пользователю.
	var ownerID int64
	if err := db.QueryRow(
		ctx,
		`SELECT user_id FROM reviews WHERE id = $1`,
		reviewID,
	).Scan(&ownerID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "review not found",
		})
	}

	if ownerID != int64(userID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you can update only your own reviews",
		})
	}

	var (
		r  ReviewDTO
		ts time.Time
	)

	if err := db.QueryRow(
		ctx,
		`UPDATE reviews
         SET rating = $1,
             comment = $2
         WHERE id = $3
         RETURNING id, user_id, book_id, rating, comment, created_at, is_approved`,
		req.Rating,
		req.Comment,
		reviewID,
	).Scan(
		&r.ID,
		&r.UserID,
		&r.BookID,
		&r.Rating,
		&r.Comment,
		&ts,
		&r.IsApproved,
	); err != nil {
		log.Printf("failed to update review: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update review",
		})
	}

	r.CreatedAt = ts.Format(time.RFC3339)

	return c.JSON(r)
}

// DELETE /api/v1/reviews/:id – удаление отзыва (только автор).
func handleDeleteReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	reviewID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || reviewID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid review id",
		})
	}

	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	ctx := c.Context()

	var ownerID int64
	if err := db.QueryRow(
		ctx,
		`SELECT user_id FROM reviews WHERE id = $1`,
		reviewID,
	).Scan(&ownerID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "review not found",
		})
	}

	if ownerID != int64(userID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you can delete only your own reviews",
		})
	}

	if _, err := db.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, reviewID); err != nil {
		log.Printf("failed to delete review: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete review",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// GET /api/v1/users/reviews – отзывы текущего пользователя (с пагинацией).
func handleListUserReviews(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	limit, offset, page, pageSize, _ := parsePagination(c)
	ctx := c.Context()

	var total int64
	if err := db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM reviews WHERE user_id = $1`,
		userID,
	).Scan(&total); err != nil {
		log.Printf("failed to count user reviews: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to count reviews",
		})
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, user_id, book_id, rating, comment, created_at, is_approved
         FROM reviews
         WHERE user_id = $1
         ORDER BY created_at DESC, id DESC
         LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("failed to query user reviews: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to query reviews",
		})
	}
	defer rows.Close()

	var items []ReviewDTO
	for rows.Next() {
		var (
			r  ReviewDTO
			ts time.Time
		)
		if err := rows.Scan(
			&r.ID,
			&r.UserID,
			&r.BookID,
			&r.Rating,
			&r.Comment,
			&ts,
			&r.IsApproved,
		); err != nil {
			log.Printf("failed to scan review: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read reviews",
			})
		}
		r.CreatedAt = ts.Format(time.RFC3339)
		items = append(items, r)
	}

	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(struct {
		Items      []ReviewDTO `json:"items"`
		Total      int64       `json:"total"`
		Page       int         `json:"page"`
		PageSize   int         `json:"page_size"`
		TotalPages int         `json:"total_pages"`
	}{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}


