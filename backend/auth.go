package main

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// User представляет пользователя в системе.
type User struct {
	ID         int       `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Phone      *string   `json:"phone,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	IsActive   bool      `json:"is_active"`
}

// JWTClaims описывает полезную нагрузку JWT.
type JWTClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Type     string `json:"type"` // "access" или "refresh"
	jwt.RegisteredClaims
}

type authResponse struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	AccessTokenExpiresIn  int64  `json:"access_token_expires_in"`  // seconds
	RefreshTokenExpiresIn int64  `json:"refresh_token_expires_in"` // seconds
}

// helper: хэширование пароля
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// helper: проверка пароля
func checkPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func generateTokens(user User) (authResponse, error) {
	now := time.Now()

	accessExp := now.Add(time.Duration(cfg.AccessTokenTTLMinutes) * time.Minute)
	refreshExp := now.Add(time.Duration(cfg.RefreshTokenTTLMinutes) * time.Minute)

	accessClaims := JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Type:     "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExp),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	refreshClaims := JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Type:     "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return authResponse{}, err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return authResponse{}, err
	}

	return authResponse{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresIn:  int64(cfg.AccessTokenTTLMinutes) * 60,
		RefreshTokenExpiresIn: int64(cfg.RefreshTokenTTLMinutes) * 60,
	}, nil
}

// authMiddleware проверяет access-токен и кладёт user_id в контекст.
func authMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "missing Authorization header",
		})
	}

	const prefix = "Bearer "
	if len(authHeader) <= len(prefix) || authHeader[:len(prefix)] != prefix {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid Authorization header format",
		})
	}

	tokenStr := authHeader[len(prefix):]

	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired token",
		})
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || claims.Type != "access" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid token type",
		})
	}

	c.Locals("userID", claims.UserID)
	return c.Next()
}

// Handlers

type registerRequest struct {
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Password  string  `json:"password"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Phone     *string `json:"phone"`
}

func handleRegister(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Username == "" || req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing required fields"})
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to hash password"})
	}

	var user User
	query := `
INSERT INTO users (username, email, password_hash, first_name, last_name, phone)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, username, email, first_name, last_name, phone, created_at, is_active;
`
	if err := db.QueryRow(
		c.Context(),
		query,
		req.Username,
		req.Email,
		hash,
		req.FirstName,
		req.LastName,
		req.Phone,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		// Для простоты не разбираем конкретный тип ошибки (уникальные поля и т.п.)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "failed to create user (maybe username or email already exists)",
		})
	}

	tokens, err := generateTokens(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate tokens",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":  user,
		"auth":  tokens,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func handleLogin(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}

	var (
		user         User
		passwordHash string
	)

	query := `
SELECT id, username, email, password_hash, first_name, last_name, phone, created_at, is_active
FROM users
WHERE email = $1;
`
	if err := db.QueryRow(
		c.Context(),
		query,
		req.Email,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&passwordHash,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid email or password"})
	}

	if !user.IsActive || !checkPassword(req.Password, passwordHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid email or password"})
	}

	tokens, err := generateTokens(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate tokens",
		})
	}

	return c.JSON(fiber.Map{
		"user": user,
		"auth": tokens,
	})
}

func handleMe(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var user User
	query := `
SELECT id, username, email, first_name, last_name, phone, created_at, is_active
FROM users
WHERE id = $1;
`
	if err := db.QueryRow(c.Context(), query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		// Если пользователь не найден, возвращаем 401, т.к. это проблема авторизации
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
	}

	return c.JSON(user)
}

// ---------- User profile ----------

// GET /api/v1/users/profile – получение профиля текущего пользователя.
func handleGetProfile(c *fiber.Ctx) error {
	return handleMe(c)
}

type updateProfileRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Phone     *string `json:"phone"`
}

// PUT /api/v1/users/profile – обновление профиля (имя, фамилия, телефон).
func handleUpdateProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req updateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	// Минимальная валидация: хотя бы одно поле должно быть передано.
	if req.FirstName == nil && req.LastName == nil && req.Phone == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "nothing to update",
		})
	}

	// Получаем текущие значения, чтобы можно было частично обновлять.
	var user User
	querySelect := `
SELECT id, username, email, first_name, last_name, phone, created_at, is_active
FROM users
WHERE id = $1;
`
	if err := db.QueryRow(c.Context(), querySelect, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		// Если пользователь не найден, возвращаем 401, т.к. это проблема авторизации
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
	}

	// Обновляем только те поля, которые пришли.
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Phone != nil {
		// Допускаем пустую строку как "очистить телефон"
		if *req.Phone == "" {
			user.Phone = nil
		} else {
			user.Phone = req.Phone
		}
	}

	queryUpdate := `
UPDATE users
SET first_name = $1,
    last_name  = $2,
    phone      = $3
WHERE id = $4
RETURNING first_name, last_name, phone;
`
	if err := db.QueryRow(
		c.Context(),
		queryUpdate,
		user.FirstName,
		user.LastName,
		user.Phone,
		userID,
	).Scan(
		&user.FirstName,
		&user.LastName,
		&user.Phone,
	); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update profile",
		})
	}

	return c.JSON(user)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func handleRefresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil || req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token is required"})
	}

	token, err := jwt.ParseWithClaims(req.RefreshToken, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired refresh token"})
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || claims.Type != "refresh" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token type"})
	}

	var user User
	query := `
SELECT id, username, email, first_name, last_name, phone, created_at, is_active
FROM users
WHERE id = $1;
`
	if err := db.QueryRow(c.Context(), query, claims.UserID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
	}

	tokens, err := generateTokens(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate tokens",
		})
	}

	return c.JSON(fiber.Map{
		"user": user,
		"auth": tokens,
	})
}

func handleLogout(c *fiber.Ctx) error {
	// В этой демо-версии JWT stateless: на сервере мы ничего не храним,
	// поэтому logout — это просто успешный ответ.
	// Клиент должен удалить токены у себя.
	return c.JSON(fiber.Map{
		"message": "logged out",
	})
}


