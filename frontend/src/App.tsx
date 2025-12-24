import React, { useEffect, useState } from "react";
import {
  Book,
  BookDetail,
  UserProfile,
  Author,
  CartItem,
  CartResponse,
  Order,
  OrderSummary,
  Review,
  fetchBooks,
  fetchBookById,
  fetchAuthorById,
  fetchAuthorBooks,
  login,
  registerUser,
  RegisterRequest,
  searchBooks,
  getProfile,
  updateProfile,
  logout as apiLogout,
  getCart,
  addCartItem,
  updateCartItem,
  deleteCartItem,
  clearCart,
  createOrder,
  fetchOrders,
  fetchOrderById,
  cancelOrder,
  fetchOrderTracking,
  fetchBookReviews,
  createBookReview,
  updateReview,
  deleteReview,
  fetchUserReviews
} from "./api";
import {
  BrowserRouter,
  Routes,
  Route,
  useNavigate,
  useParams,
  Link,
  Navigate
} from "react-router-dom";

interface AuthState {
  accessToken: string | null;
  email: string | null;
}

const AUTH_KEY = "bookstore_auth";

function loadAuth(): AuthState {
  try {
    const raw = localStorage.getItem(AUTH_KEY);
    if (!raw) return { accessToken: null, email: null };
    return JSON.parse(raw) as AuthState;
  } catch {
    return { accessToken: null, email: null };
  }
}

function saveAuth(state: AuthState) {
  localStorage.setItem(AUTH_KEY, JSON.stringify(state));
}

function clearAuth() {
  localStorage.removeItem(AUTH_KEY);
}

export const App: React.FC = () => {
  const [auth, setAuth] = useState<AuthState>(() => loadAuth());
  const [authMode, setAuthMode] = useState<"login" | "register">("login");

  const handleLoggedIn = (token: string, email: string) => {
    const next = { accessToken: token, email };
    setAuth(next);
    saveAuth(next);
  };

  const handleLogout = () => {
    setAuth({ accessToken: null, email: null });
    clearAuth();
  };

  const isLoggedIn = !!auth.accessToken;

  return (
    <BrowserRouter>
      <div style={styles.page}>
        <header style={styles.header}>
          <h1 style={{ margin: 0 }}>
            <Link to="/" style={{ color: "#fff", textDecoration: "none" }}>
              Книжный магазин
            </Link>
          </h1>
          {isLoggedIn && (
            <div style={styles.userInfo}>
              <Link
                to="/"
                style={{
                  color: "#fff",
                  marginRight: 16,
                  textDecoration: "none"
                }}
              >
                Каталог
              </Link>
              <Link
                to="/cart"
                style={{
                  color: "#fff",
                  marginRight: 16,
                  textDecoration: "none"
                }}
              >
                Корзина
              </Link>
              <Link
                to="/orders"
                style={{
                  color: "#fff",
                  marginRight: 16,
                  textDecoration: "none"
                }}
              >
                Заказы
              </Link>
              <Link
                to="/account"
                style={{
                  color: "#fff",
                  marginRight: 16,
                  textDecoration: "none"
                }}
              >
                Личный кабинет
              </Link>
              <span style={{ marginRight: 12 }}>Вы вошли как {auth.email}</span>
              <button style={styles.buttonSecondary} onClick={handleLogout}>
                Выйти
              </button>
            </div>
          )}
        </header>

        <main style={styles.main}>
          {!isLoggedIn ? (
            <div style={styles.authWrapper}>
              <div style={styles.authTabs}>
                <button
                  type="button"
                  style={{
                    ...styles.tabButton,
                    ...(authMode === "login" ? styles.tabButtonActive : {})
                  }}
                  onClick={() => setAuthMode("login")}
                >
                  Вход
                </button>
                <button
                  type="button"
                  style={{
                    ...styles.tabButton,
                    ...(authMode === "register" ? styles.tabButtonActive : {})
                  }}
                  onClick={() => setAuthMode("register")}
                >
                  Регистрация
                </button>
              </div>
              {authMode === "login" ? (
                <LoginForm onLoggedIn={handleLoggedIn} />
              ) : (
                <RegisterForm onLoggedIn={handleLoggedIn} />
              )}
            </div>
          ) : (
            <Routes>
              <Route
                path="/"
                element={
                  <CatalogPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/books/:id"
                element={
                  <BookPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/authors/:id"
                element={
                  <AuthorPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/cart"
                element={
                  <CartPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/orders"
                element={
                  <OrdersPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/orders/:id"
                element={
                  <OrderDetailPage
                    accessToken={auth.accessToken!}
                    onUnauthorized={handleLogout}
                  />
                }
              />
              <Route
                path="/account"
                element={
                  <AccountPage
                    accessToken={auth.accessToken!}
                    onLoggedOut={handleLogout}
                  />
                }
              />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          )}
        </main>
      </div>
    </BrowserRouter>
  );
};

// -------- Страницы после авторизации --------

interface CatalogPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const CatalogPage: React.FC<CatalogPageProps> = ({ accessToken, onUnauthorized }) => {
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [cartMessage, setCartMessage] = useState<string | null>(null);
  const [cartError, setCartError] = useState<string | null>(null);

  // реактивный поиск по изменению searchQuery
  useEffect(() => {
    let cancelled = false;

    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const data =
          searchQuery.trim().length === 0
            ? await fetchBooks(accessToken)
            : await searchBooks(searchQuery.trim(), accessToken);
        if (!cancelled) {
          setBooks(data.items);
        }
      } catch (e: any) {
        if (!cancelled) {
          if (e.status === 401) {
            onUnauthorized();
            return;
          }
          setError(e.message || "Ошибка загрузки книг");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    load();

    return () => {
      cancelled = true;
    };
  }, [accessToken, searchQuery]);

  const navigate = useNavigate();

  const handleAddToCart = async (book: Book) => {
    setCartError(null);
    setCartMessage(null);
    try {
      await addCartItem(accessToken, book.id, 1);
      setCartMessage(`Книга "${book.title}" добавлена в корзину`);
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setCartError(e.message || "Не удалось добавить в корзину");
    }
  };

  return (
    <>
      {cartError && <p style={styles.error}>{cartError}</p>}
      {cartMessage && (
        <p style={{ color: "#16a34a", fontSize: 13 }}>{cartMessage}</p>
      )}
      <BooksList
        books={books}
        loading={loading}
        error={error}
        searchQuery={searchQuery}
        onSearchQueryChange={setSearchQuery}
        onReload={() => {
          setSearchQuery(""); // сбрасываем в пустую строку -> useEffect подгрузит все книги
        }}
        onSelectBook={(b) => navigate(`/books/${b.id}`)}
        onAddToCart={handleAddToCart}
      />
    </>
  );
};

interface BookPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const BookPage: React.FC<BookPageProps> = ({ accessToken, onUnauthorized }) => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [book, setBook] = useState<BookDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [addError, setAddError] = useState<string | null>(null);
  const [addSuccess, setAddSuccess] = useState<string | null>(null);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [reviewsError, setReviewsError] = useState<string | null>(null);
  const [reviewsLoading, setReviewsLoading] = useState(false);
  const [newRating, setNewRating] = useState(5);
  const [newComment, setNewComment] = useState("");
  const [savingReview, setSavingReview] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editRating, setEditRating] = useState(5);
  const [editComment, setEditComment] = useState("");

  if (!id) {
    return (
      <div>
        <button
          type="button"
          style={{ ...styles.buttonSecondary, marginBottom: 12 }}
          onClick={() => navigate(-1)}
        >
          ← Назад
        </button>
        <div style={styles.card}>
          <p>Не указан ID книги</p>
        </div>
      </div>
    );
  }

  useEffect(() => {
    if (!id) return;
    let cancelled = false;

    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const data = await fetchBookById(Number(id), accessToken);
        if (!cancelled) {
          setBook(data);
        }
      } catch (e: any) {
        if (!cancelled) {
          if (e.status === 401) {
            setTimeout(() => {
              onUnauthorized();
            }, 100);
            return;
          }
          setError(e.message || "Не удалось загрузить книгу");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    load();

    return () => {
      cancelled = true;
    };
  }, [id, accessToken]);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const loadReviews = async () => {
      setReviewsLoading(true);
      setReviewsError(null);
      try {
        const data = await fetchBookReviews(accessToken, Number(id));
        if (!cancelled) {
          setReviews(Array.isArray(data) ? data : []);
        }
      } catch (e: any) {
        if (!cancelled) {
          if (e.status === 401) {
            setTimeout(() => {
              onUnauthorized();
            }, 100);
            return;
          }
          setReviewsError(e.message || "Не удалось загрузить отзывы");
        }
      } finally {
        if (!cancelled) {
          setReviewsLoading(false);
        }
      }
    };
    loadReviews();
    return () => {
      cancelled = true;
    };
  }, [id, accessToken, onUnauthorized]);

  const handleAddToCart = async (bookId: number) => {
    setAddError(null);
    setAddSuccess(null);
    try {
      await addCartItem(accessToken, bookId, 1);
      setAddSuccess("Книга добавлена в корзину");
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setAddError(e.message || "Не удалось добавить в корзину");
    }
  };

  const handleCreateReview = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!id) return;
    setSavingReview(true);
    setReviewsError(null);
    try {
      const r = await createBookReview(accessToken, Number(id), {
        rating: newRating,
        comment: newComment.trim() || undefined
      });
      setReviews((prev) => [r, ...prev]);
      setNewRating(5);
      setNewComment("");
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setReviewsError(e.message || "Не удалось добавить отзыв");
    } finally {
      setSavingReview(false);
    }
  };

  const startEditReview = (r: Review) => {
    setEditingId(r.id);
    setEditRating(r.rating);
    setEditComment(r.comment || "");
  };

  const handleUpdateReview = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId == null) return;
    setSavingReview(true);
    setReviewsError(null);
    try {
      const updated = await updateReview(accessToken, editingId, {
        rating: editRating,
        comment: editComment.trim() || undefined
      });
      setReviews((prev) =>
        prev.map((r) => (r.id === updated.id ? updated : r))
      );
      setEditingId(null);
      setEditComment("");
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setReviewsError(e.message || "Не удалось обновить отзыв");
    } finally {
      setSavingReview(false);
    }
  };

  const handleDeleteReview = async (r: Review) => {
    if (!window.confirm("Удалить этот отзыв?")) return;
    try {
      await deleteReview(accessToken, r.id);
      setReviews((prev) => prev.filter((x) => x.id !== r.id));
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setReviewsError(e.message || "Не удалось удалить отзыв");
    }
  };

  return (
    <>
      <button
        type="button"
        style={{ ...styles.buttonSecondary, marginBottom: 12 }}
        onClick={() => navigate(-1)}
      >
        ← Назад
      </button>
      {addError && <p style={styles.error}>{addError}</p>}
      {addSuccess && (
        <p style={{ color: "#16a34a", fontSize: 13 }}>{addSuccess}</p>
      )}
      <BookDetailPanel
        book={book}
        loading={loading}
        error={error}
        onClose={() => navigate("/")}
        onAddToCart={handleAddToCart}
      />
      <div style={{ marginTop: 24 }}>
        <h3>Отзывы</h3>
        {reviewsLoading && <p>Загрузка отзывов...</p>}
        {reviewsError && <p style={styles.error}>{reviewsError}</p>}
        {!reviewsLoading && reviews && reviews.length === 0 && (
          <p>Отзывов пока нет. Будьте первым!</p>
        )}

        {reviews && reviews.length > 0 && (
          <div style={{ marginTop: 8 }}>
            {reviews.map((r) => (
              <div
                key={r.id}
                style={{
                  borderBottom: "1px solid #e5e7eb",
                  padding: "8px 0"
                }}
              >
                <div style={{ fontWeight: 500 }}>
                  Оценка: {r.rating} / 5
                </div>
                {r.comment && (
                  <div style={{ fontSize: 14, marginTop: 4 }}>{r.comment}</div>
                )}
                <div style={{ fontSize: 12, color: "#6b7280", marginTop: 2 }}>
                  {new Date(r.created_at).toLocaleString("ru-RU")}{" "}
                  {r.is_approved ? "(одобрен)" : "(на модерации)"}
                </div>
                <div style={{ marginTop: 4, display: "flex", gap: 8 }}>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => startEditReview(r)}
                  >
                    Редактировать
                  </button>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => handleDeleteReview(r)}
                  >
                    Удалить
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        <div style={{ marginTop: 16 }}>
          <h4>{editingId ? "Редактировать отзыв" : "Добавить отзыв"}</h4>
          <form
            onSubmit={editingId ? handleUpdateReview : handleCreateReview}
            style={styles.form}
          >
            <label style={styles.label}>
              Оценка (1–5)
              <input
                type="number"
                min={1}
                max={5}
                style={styles.input}
                value={editingId ? editRating : newRating}
                onChange={(e) =>
                  editingId
                    ? setEditRating(Number(e.target.value))
                    : setNewRating(Number(e.target.value))
                }
                required
              />
            </label>
            <label style={styles.label}>
              Комментарий
              <textarea
                style={{ ...styles.input, minHeight: 80 }}
                value={editingId ? editComment : newComment}
                onChange={(e) =>
                  editingId
                    ? setEditComment(e.target.value)
                    : setNewComment(e.target.value)
                }
              />
            </label>
            <div style={{ display: "flex", gap: 8 }}>
              <button
                type="submit"
                style={styles.buttonPrimary}
                disabled={savingReview}
              >
                {savingReview
                  ? "Сохраняем..."
                  : editingId
                  ? "Сохранить"
                  : "Оставить отзыв"}
              </button>
              {editingId && (
                <button
                  type="button"
                  style={styles.buttonSecondary}
                  onClick={() => {
                    setEditingId(null);
                    setEditComment("");
                  }}
                >
                  Отмена
                </button>
              )}
            </div>
          </form>
        </div>
      </div>
    </>
  );
};

interface AuthorPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const AuthorPage: React.FC<AuthorPageProps> = ({ accessToken, onUnauthorized }) => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [author, setAuthor] = useState<Author | null>(null);
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;

    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const [a, booksResp] = await Promise.all([
          fetchAuthorById(Number(id), accessToken),
          fetchAuthorBooks(Number(id), accessToken)
        ]);
        if (cancelled) return;
        setAuthor(a);
        setBooks(booksResp.items);
      } catch (e: any) {
        if (!cancelled) {
          if (e.status === 401) {
            onUnauthorized();
            return;
          }
          setError(e.message || "Не удалось загрузить автора");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    load();

    return () => {
      cancelled = true;
    };
  }, [id, accessToken]);

  return (
    <>
      <button
        type="button"
        style={{ ...styles.buttonSecondary, marginBottom: 12 }}
        onClick={() => navigate(-1)}
      >
        ← Назад
      </button>

      {loading && <p>Загрузка информации об авторе...</p>}
      {error && <p style={styles.error}>{error}</p>}

      {author && !loading && !error && (
        <div style={styles.card}>
          <h2 style={{ marginTop: 0 }}>{author.full_name}</h2>
          {author.biography && (
            <p style={{ fontSize: 14, lineHeight: 1.5 }}>{author.biography}</p>
          )}
        </div>
      )}

      <h3 style={{ marginTop: 24 }}>Книги автора</h3>
      {books.length === 0 && !loading && !error && <p>Книг этого автора пока нет.</p>}

      <div style={styles.grid}>
        {books.map((b) => (
          <button
            key={b.id}
            style={styles.bookCard}
            type="button"
            onClick={() => navigate(`/books/${b.id}`)}
          >
            {b.cover_image_url && (
              <img
                src={b.cover_image_url}
                alt={b.title}
                style={{ width: "100%", height: 200, objectFit: "cover", borderRadius: 8 }}
              />
            )}
            <h3 style={{ margin: "12px 0 4px" }}>{b.title}</h3>
            <div style={{ fontWeight: 600, marginBottom: 4 }}>{b.price.toFixed(2)} ₽</div>
            <div style={{ fontSize: 12, color: b.is_available ? "#2e7d32" : "#c62828" }}>
              {b.is_available ? "В наличии" : "Нет в наличии"}
            </div>
          </button>
        ))}
      </div>
    </>
  );
};

interface AccountPageProps {
  accessToken: string;
  onLoggedOut: () => void;
}

const AccountPage: React.FC<AccountPageProps> = ({
  accessToken,
  onLoggedOut
}) => {
  const [profile, setProfile] = useState<UserProfile | null>(null);
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [phone, setPhone] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [userReviews, setUserReviews] = useState<Review[]>([]);
  const [reviewsError, setReviewsError] = useState<string | null>(null);
  const [reviewsLoading, setReviewsLoading] = useState(false);

  // Простая проверка - если нет токена, сразу выходим
  useEffect(() => {
    if (!accessToken) {
      onLoggedOut();
    }
  }, [accessToken, onLoggedOut]);

  if (!accessToken) {
    return (
      <div>
        <div style={styles.card}>
          <p>Требуется авторизация</p>
        </div>
      </div>
    );
  }

  useEffect(() => {
    if (!accessToken) {
      onLoggedOut();
      return;
    }
    
    let cancelled = false;
    setLoading(true);
    setError(null);
    
    getProfile(accessToken)
      .then((data) => {
        if (cancelled) return;
        if (!accessToken) {
          // Если токен был удален во время загрузки, не обновляем состояние
          return;
        }
        setProfile(data);
        setFirstName(data.first_name || "");
        setLastName(data.last_name || "");
        setPhone(data.phone || "");
        setError(null);
      })
      .catch((e: any) => {
        if (cancelled) return;
        if (e.status === 401 || e.status === 404) {
          // 401 - неавторизован, 404 - пользователь не найден (тоже нужно разлогинить)
          setLoading(false);
          setError("Сессия истекла. Перенаправление на страницу входа...");
          // Даем компоненту время отрендериться перед редиректом
          setTimeout(() => {
            onLoggedOut();
          }, 500);
          return;
        }
        setError(e.message || "Не удалось загрузить профиль");
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [accessToken, onLoggedOut]);

  useEffect(() => {
    let cancelled = false;
    const loadUserReviews = async () => {
      setReviewsLoading(true);
      setReviewsError(null);
      try {
        const data = await fetchUserReviews(accessToken);
        if (!cancelled) {
          setUserReviews(data.items);
        }
      } catch (e: any) {
        if (cancelled) return;
        if (e.status === 401) {
          // Не устанавливаем unauthorized здесь, т.к. это может быть только для отзывов
          // Если токен истек, то и профиль упадет с 401
          onLoggedOut();
          return;
        }
        setReviewsError(e.message || "Не удалось загрузить ваши отзывы");
      } finally {
        if (!cancelled) {
          setReviewsLoading(false);
        }
      }
    };
    loadUserReviews();
    return () => {
      cancelled = true;
    };
  }, [accessToken, onLoggedOut]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setSuccess(null);
    try {
      const updated = await updateProfile(accessToken, {
        first_name: firstName,
        last_name: lastName,
        phone: phone || undefined
      });
      setProfile(updated);
      setSuccess("Профиль успешно обновлён");
    } catch (err: any) {
      if (err.status === 401) {
        onLoggedOut();
        return;
      }
      setError(err.message || "Не удалось сохранить профиль");
    } finally {
      setSaving(false);
    }
  };

  const handleLogoutClick = async () => {
    if (accessToken) {
      try {
        await apiLogout(accessToken);
      } catch (e) {
        // Игнорируем ошибки при выходе
      }
    }
    onLoggedOut();
  };

  if (loading) {
    return (
      <div>
        <div style={styles.card}>
          <p>Загрузка профиля...</p>
        </div>
      </div>
    );
  }

  if (!profile) {
    return (
      <div>
        <div style={styles.card}>
          <h2>Личный кабинет</h2>
          <p>Не удалось загрузить данные профиля.</p>
          {error && <p style={styles.error}>{error}</p>}
          <button style={styles.buttonSecondary} onClick={handleLogoutClick}>
            Выйти
          </button>
        </div>
      </div>
    );
  }

  return (
    <div>
      <div style={styles.card}>
      <h2>Личный кабинет</h2>
      <p>
        <strong>Логин:</strong> {profile.username}
      </p>
      <p>
        <strong>Email:</strong> {profile.email}
      </p>
      <form onSubmit={handleSave} style={styles.form}>
        <label style={styles.label}>
          Имя
          <input
            style={styles.input}
            value={firstName}
            onChange={(e) => setFirstName(e.target.value)}
          />
        </label>
        <label style={styles.label}>
          Фамилия
          <input
            style={styles.input}
            value={lastName}
            onChange={(e) => setLastName(e.target.value)}
          />
        </label>
        <label style={styles.label}>
          Телефон
          <input
            style={styles.input}
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
          />
        </label>
        {error && <p style={styles.error}>{error}</p>}
        {success && <p style={{ color: "green", fontSize: 13 }}>{success}</p>}
        <button
          type="submit"
          style={styles.buttonPrimary}
          disabled={saving}
        >
          {saving ? "Сохранение..." : "Сохранить"}
        </button>
      </form>
      <hr style={{ margin: "16px 0" }} />
      <button style={styles.buttonSecondary} onClick={handleLogoutClick}>
        Выйти из системы
      </button>
      <hr style={{ margin: "24px 0" }} />
      <h3>Мои отзывы</h3>
      {reviewsLoading && <p>Загрузка отзывов...</p>}
      {reviewsError && <p style={styles.error}>{reviewsError}</p>}
      {!reviewsLoading && !reviewsError && userReviews && userReviews.length === 0 && (
        <p>Вы ещё не оставляли отзывы.</p>
      )}
      {userReviews && userReviews.length > 0 && (
        <div style={{ marginTop: 8 }}>
          {userReviews.map((r) => (
            <div
              key={r.id}
              style={{
                borderBottom: "1px solid #e5e7eb",
                padding: "6px 0"
              }}
            >
              <div style={{ fontWeight: 500 }}>
                Книга #{r.book_id}, оценка {r.rating}/5
              </div>
              {r.comment && (
                <div style={{ fontSize: 14, marginTop: 2 }}>{r.comment}</div>
              )}
              <div style={{ fontSize: 12, color: "#6b7280" }}>
                {new Date(r.created_at).toLocaleString("ru-RU")}
              </div>
            </div>
          ))}
        </div>
      )}
      </div>
    </div>
  );
};

interface CartPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const CartPage: React.FC<CartPageProps> = ({ accessToken, onUnauthorized }) => {
  const navigate = useNavigate();
  const [cart, setCart] = useState<CartResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadCart = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await getCart(accessToken);
      setCart(data);
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setError(e.message || "Не удалось загрузить корзину");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadCart();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  const handleIncrease = async (item: CartItem) => {
    try {
      const updated = await updateCartItem(accessToken, item.id, item.quantity + 1);
      if (!cart) return;
      const items = cart.items.map((it) =>
        it.id === item.id ? { ...it, ...updated } : it
      );
      const total_amount = items.reduce((sum, it) => sum + it.subtotal, 0);
      const total_items = items.reduce((sum, it) => sum + it.quantity, 0);
      setCart({ items, total_amount, total_items });
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setError(e.message || "Не удалось обновить корзину");
    }
  };

  const handleDecrease = async (item: CartItem) => {
    if (item.quantity <= 1) {
      return handleRemove(item);
    }
    try {
      const updated = await updateCartItem(accessToken, item.id, item.quantity - 1);
      if (!cart) return;
      const items = cart.items.map((it) =>
        it.id === item.id ? { ...it, ...updated } : it
      );
      const total_amount = items.reduce((sum, it) => sum + it.subtotal, 0);
      const total_items = items.reduce((sum, it) => sum + it.quantity, 0);
      setCart({ items, total_amount, total_items });
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setError(e.message || "Не удалось обновить корзину");
    }
  };

  const handleRemove = async (item: CartItem) => {
    try {
      await deleteCartItem(accessToken, item.id);
      if (!cart) return;
      const items = cart.items.filter((it) => it.id !== item.id);
      const total_amount = items.reduce((sum, it) => sum + it.subtotal, 0);
      const total_items = items.reduce((sum, it) => sum + it.quantity, 0);
      setCart({ items, total_amount, total_items });
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setError(e.message || "Не удалось удалить элемент из корзины");
    }
  };

  const handleClear = async () => {
    try {
      await clearCart(accessToken);
      setCart({ items: [], total_amount: 0, total_items: 0 });
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setError(e.message || "Не удалось очистить корзину");
    }
  };

  const totalAmount = cart?.total_amount ?? 0;
  const totalItems = cart?.total_items ?? 0;

  const [orderError, setOrderError] = useState<string | null>(null);
  const [orderSuccess, setOrderSuccess] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [fullName, setFullName] = useState("");
  const [addressLine, setAddressLine] = useState("");
  const [city, setCity] = useState("");
  const [postalCode, setPostalCode] = useState("");
  const [country, setCountry] = useState("");

  const handleCreateOrder = async (e: React.FormEvent) => {
    e.preventDefault();
    setOrderError(null);
    setOrderSuccess(null);
    if (!cart || cart.items.length === 0) {
      setOrderError("Корзина пуста");
      return;
    }
    setCreating(true);
    try {
      const shipping_address = {
        full_name: fullName,
        address_line: addressLine,
        city,
        postal_code: postalCode,
        country
      };
      const order = await createOrder(accessToken, { shipping_address });
      setOrderSuccess(`Заказ ${order.order_number} успешно создан`);
      // после успешного заказа корзина на бэке очищается, обновим и на фронте
      setCart({ items: [], total_amount: 0, total_items: 0 });
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setOrderError(e.message || "Не удалось оформить заказ");
    } finally {
      setCreating(false);
    }
  };

  return (
    <>
      <button
        type="button"
        style={{ ...styles.buttonSecondary, marginBottom: 12 }}
        onClick={() => navigate(-1)}
      >
        ← Назад
      </button>

      <div style={styles.card}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <h2 style={{ margin: 0 }}>Корзина</h2>
          <button
            type="button"
            style={styles.buttonSecondary}
            onClick={handleClear}
            disabled={!cart || cart.items.length === 0}
          >
            Очистить корзину
          </button>
        </div>

        {loading && <p>Загрузка корзины...</p>}
        {error && <p style={styles.error}>{error}</p>}
        {orderError && <p style={styles.error}>{orderError}</p>}
        {orderSuccess && (
          <p style={{ color: "#16a34a", fontSize: 13 }}>{orderSuccess}</p>
        )}
        {!loading && cart && cart.items.length === 0 && (
          <p style={{ marginTop: 12 }}>Ваша корзина пуста.</p>
        )}

        {cart && cart.items.length > 0 && (
          <div style={{ marginTop: 16 }}>
            {cart.items.map((item) => (
              <div
                key={item.id}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: "8px 0",
                  borderBottom: "1px solid #e5e7eb"
                }}
              >
                <div style={{ flex: 1 }}>
                  <div style={{ fontWeight: 500 }}>{item.title}</div>
                  <div style={{ fontSize: 12, color: "#4b5563" }}>
                    {item.is_in_stock ? "В наличии" : "Нет в наличии"}
                  </div>
                  <div style={{ fontSize: 13 }}>
                    Цена: {item.price.toFixed(2)} ₽, Сумма: {item.subtotal.toFixed(2)} ₽
                  </div>
                </div>
                <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => handleDecrease(item)}
                  >
                    −
                  </button>
                  <span>{item.quantity}</span>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => handleIncrease(item)}
                  >
                    +
                  </button>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => handleRemove(item)}
                  >
                    Удалить
                  </button>
                </div>
              </div>
            ))}

            <div style={{ marginTop: 16, fontWeight: 600 }}>
              Всего товаров: {totalItems}, на сумму: {totalAmount.toFixed(2)} ₽
            </div>
          </div>
        )}

        {cart && cart.items.length > 0 && (
          <div style={{ marginTop: 24 }}>
            <h3 style={{ marginTop: 0 }}>Оформление заказа</h3>
            <form onSubmit={handleCreateOrder} style={styles.form}>
              <label style={styles.label}>
                ФИО
                <input
                  style={styles.input}
                  value={fullName}
                  onChange={(e) => setFullName(e.target.value)}
                  required
                />
              </label>
              <label style={styles.label}>
                Адрес
                <input
                  style={styles.input}
                  value={addressLine}
                  onChange={(e) => setAddressLine(e.target.value)}
                  required
                />
              </label>
              <label style={styles.label}>
                Город
                <input
                  style={styles.input}
                  value={city}
                  onChange={(e) => setCity(e.target.value)}
                  required
                />
              </label>
              <label style={styles.label}>
                Индекс
                <input
                  style={styles.input}
                  value={postalCode}
                  onChange={(e) => setPostalCode(e.target.value)}
                />
              </label>
              <label style={styles.label}>
                Страна
                <input
                  style={styles.input}
                  value={country}
                  onChange={(e) => setCountry(e.target.value)}
                  required
                />
              </label>
              <button
                type="submit"
                style={styles.buttonPrimary}
                disabled={creating}
              >
                {creating ? "Оформляем..." : "Оформить заказ"}
              </button>
            </form>
          </div>
        )}
      </div>
    </>
  );
};

interface OrdersPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const OrdersPage: React.FC<OrdersPageProps> = ({
  accessToken,
  onUnauthorized
}) => {
  const navigate = useNavigate();
  const [orders, setOrders] = useState<OrderSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const data = await fetchOrders(accessToken);
        if (!cancelled) {
          setOrders(data.items);
        }
      } catch (e: any) {
        if (!cancelled) {
          if (e.status === 401) {
            onUnauthorized();
            return;
          }
          setError(e.message || "Не удалось загрузить заказы");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    load();
    return () => {
      cancelled = true;
    };
  }, [accessToken, onUnauthorized]);

  return (
    <>
      <button
        type="button"
        style={{ ...styles.buttonSecondary, marginBottom: 12 }}
        onClick={() => navigate(-1)}
      >
        ← Назад
      </button>

      <div style={styles.card}>
        <h2 style={{ marginTop: 0 }}>Мои заказы</h2>
        {loading && <p>Загрузка...</p>}
        {error && <p style={styles.error}>{error}</p>}
        {!loading && !error && orders.length === 0 && (
          <p>У вас пока нет заказов.</p>
        )}

        {orders.length > 0 && (
          <div style={{ marginTop: 12 }}>
            {orders.map((o) => (
              <div
                key={o.id}
                style={{
                  padding: "8px 0",
                  borderBottom: "1px solid #e5e7eb",
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center"
                }}
              >
                <div>
                  <div style={{ fontWeight: 500 }}>
                    Заказ {o.order_number} ({o.total_amount.toFixed(2)} ₽)
                  </div>
                  <div style={{ fontSize: 12, color: "#4b5563" }}>
                    Статус: {o.status}
                  </div>
                  <div style={{ fontSize: 12, color: "#6b7280" }}>
                    Создан: {new Date(o.created_at).toLocaleString("ru-RU")}
                  </div>
                </div>
                <div style={{ display: "flex", gap: 8 }}>
                  <button
                    type="button"
                    style={styles.buttonSecondary}
                    onClick={() => navigate(`/orders/${o.id}`)}
                  >
                    Детали
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </>
  );
};

interface OrderDetailPageProps {
  accessToken: string;
  onUnauthorized: () => void;
}

const OrderDetailPage: React.FC<OrderDetailPageProps> = ({
  accessToken,
  onUnauthorized
}) => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [order, setOrder] = useState<Order | null>(null);
  const [trackingStatus, setTrackingStatus] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [cancelError, setCancelError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const [ord, track] = await Promise.all([
          fetchOrderById(accessToken, Number(id)),
          fetchOrderTracking(accessToken, Number(id))
        ]);
        if (cancelled) return;
        setOrder(ord);
        setTrackingStatus(track.status);
      } catch (e: any) {
        if (cancelled) return;
        if (e.status === 401) {
          onUnauthorized();
          return;
        }
        setError(e.message || "Не удалось загрузить заказ");
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    load();
    return () => {
      cancelled = true;
    };
  }, [accessToken, id, onUnauthorized]);

  const handleCancel = async () => {
    if (!order) return;
    setCancelError(null);
    try {
      const res = await cancelOrder(accessToken, order.id);
      setOrder({ ...order, status: res.status, updated_at: res.updated_at });
      setTrackingStatus(res.status);
    } catch (e: any) {
      if (e.status === 401) {
        onUnauthorized();
        return;
      }
      setCancelError(e.message || "Не удалось отменить заказ");
    }
  };

  return (
    <>
      <button
        type="button"
        style={{ ...styles.buttonSecondary, marginBottom: 12 }}
        onClick={() => navigate(-1)}
      >
        ← Назад
      </button>

      <div style={styles.card}>
        {loading && <p>Загрузка заказа...</p>}
        {error && <p style={styles.error}>{error}</p>}

        {order && !loading && !error && (
          <>
            <h2 style={{ marginTop: 0 }}>Заказ {order.order_number}</h2>
            <p>
              <strong>Статус:</strong> {trackingStatus || order.status}
            </p>
            <p>
              <strong>Сумма:</strong> {order.total_amount.toFixed(2)} ₽
            </p>
            <p>
              <strong>Создан:</strong>{" "}
              {new Date(order.created_at).toLocaleString("ru-RU")}
            </p>
            <p>
              <strong>Обновлён:</strong>{" "}
              {new Date(order.updated_at).toLocaleString("ru-RU")}
            </p>

            <h3>Товары</h3>
            {order.items.length === 0 && <p>Товары не найдены.</p>}
            {order.items.map((it, idx) => (
              <div
                key={idx}
                style={{
                  padding: "6px 0",
                  borderBottom: "1px solid #e5e7eb"
                }}
              >
                <div style={{ fontWeight: 500 }}>{it.title}</div>
                <div style={{ fontSize: 13 }}>
                  Кол-во: {it.quantity}, цена: {it.unit_price.toFixed(2)} ₽,
                  сумма: {it.total_price.toFixed(2)} ₽
                </div>
              </div>
            ))}

            {cancelError && <p style={styles.error}>{cancelError}</p>}
            {order.status !== "cancelled" && order.status !== "delivered" && (
              <button
                type="button"
                style={{ ...styles.buttonSecondary, marginTop: 16 }}
                onClick={handleCancel}
              >
                Отменить заказ
              </button>
            )}
          </>
        )}
      </div>
    </>
  );
};

interface LoginFormProps {
  onLoggedIn: (accessToken: string, email: string) => void;
}

const LoginForm: React.FC<LoginFormProps> = ({ onLoggedIn }) => {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const res = await login(email, password);
      onLoggedIn(res.auth.access_token, res.user.email);
    } catch (err: any) {
      setError(err.message || "Ошибка входа");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={styles.card}>
      <h2>Вход</h2>
      <form onSubmit={handleSubmit} style={styles.form}>
        <label style={styles.label}>
          Email
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Пароль
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            style={styles.input}
          />
        </label>
        {error && <div style={styles.error}>{error}</div>}
        <button type="submit" style={styles.buttonPrimary} disabled={loading}>
          {loading ? "Входим..." : "Войти"}
        </button>
      </form>
      <p style={{ marginTop: 16, fontSize: 12, color: "#666" }}>
        Если у вас ещё нет аккаунта, перейдите на вкладку &laquo;Регистрация&raquo;.
      </p>
    </div>
  );
};

interface RegisterFormProps {
  onLoggedIn: (accessToken: string, email: string) => void;
}

const RegisterForm: React.FC<RegisterFormProps> = ({ onLoggedIn }) => {
  const [form, setForm] = useState<RegisterRequest>({
    username: "",
    email: "",
    password: "",
    first_name: "",
    last_name: "",
    phone: ""
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleChange = (field: keyof RegisterRequest) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setForm((prev) => ({ ...prev, [field]: e.target.value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const payload: RegisterRequest = {
        ...form,
        phone: form.phone || undefined
      };
      const res = await registerUser(payload);
      onLoggedIn(res.auth.access_token, res.user.email);
    } catch (err: any) {
      setError(err.message || "Ошибка регистрации");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={styles.card}>
      <h2>Регистрация</h2>
      <form onSubmit={handleSubmit} style={styles.form}>
        <label style={styles.label}>
          Логин
          <input
            type="text"
            value={form.username}
            onChange={handleChange("username")}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Email
          <input
            type="email"
            value={form.email}
            onChange={handleChange("email")}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Пароль
          <input
            type="password"
            value={form.password}
            onChange={handleChange("password")}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Имя
          <input
            type="text"
            value={form.first_name}
            onChange={handleChange("first_name")}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Фамилия
          <input
            type="text"
            value={form.last_name}
            onChange={handleChange("last_name")}
            required
            style={styles.input}
          />
        </label>
        <label style={styles.label}>
          Телефон
          <input
            type="tel"
            value={form.phone || ""}
            onChange={handleChange("phone")}
            style={styles.input}
          />
        </label>
        {error && <div style={styles.error}>{error}</div>}
        <button type="submit" style={styles.buttonPrimary} disabled={loading}>
          {loading ? "Регистрируем..." : "Зарегистрироваться"}
        </button>
      </form>
    </div>
  );
};

interface BooksListProps {
  books: Book[];
  loading: boolean;
  error: string | null;
  searchQuery: string;
  onSearchQueryChange: (q: string) => void;
  onReload: () => void;
  onSelectBook: (book: Book) => void;
  onAddToCart?: (book: Book) => void;
}

const BooksList: React.FC<BooksListProps> = ({
  books,
  loading,
  error,
  searchQuery,
  onSearchQueryChange,
  onReload,
  onSelectBook,
  onAddToCart
}) => {
  return (
    <div>
      <div style={styles.booksHeader}>
        <h2>Каталог книг</h2>
        <div style={styles.searchRow}>
          <input
            type="text"
            placeholder="Поиск по названию..."
            value={searchQuery}
            onChange={(e) => onSearchQueryChange(e.target.value)}
            style={styles.input}
          />
          <button style={styles.buttonSecondary} onClick={onReload} disabled={loading}>
            Сбросить
          </button>
        </div>
      </div>

      {loading && <p>Загрузка книг...</p>}
      {error && <p style={styles.error}>{error}</p>}
      {!loading && !error && books.length === 0 && <p>Книг пока нет.</p>}

      <div style={styles.grid}>
        {books.map((b) => (
          <div key={b.id} style={styles.bookCard}>
            <button
              type="button"
              onClick={() => onSelectBook(b)}
              style={{ border: "none", background: "transparent", padding: 0, textAlign: "left", width: "100%", cursor: "pointer" }}
            >
              {b.cover_image_url && (
                <img
                  src={b.cover_image_url}
                  alt={b.title}
                  style={{ width: "100%", height: 200, objectFit: "cover", borderRadius: 8 }}
                />
              )}
              <h3 style={{ margin: "12px 0 4px" }}>{b.title}</h3>
              <div style={{ fontWeight: 600, marginBottom: 4 }}>{b.price.toFixed(2)} ₽</div>
              <div style={{ fontSize: 12, color: b.is_available ? "#2e7d32" : "#c62828" }}>
                {b.is_available ? "В наличии" : "Нет в наличии"}
              </div>
            </button>
            {onAddToCart && (
              <button
                type="button"
                style={{ ...styles.buttonPrimary, marginTop: 8, width: "100%" }}
                onClick={() => onAddToCart(b)}
              >
                Добавить в корзину
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
};

interface BookDetailPanelProps {
  book: BookDetail | null;
  loading: boolean;
  error: string | null;
  onClose: () => void;
  onAddToCart?: (bookId: number) => void;
}

const BookDetailPanel: React.FC<BookDetailPanelProps> = ({
  book,
  loading,
  error,
  onClose,
  onAddToCart
}) => {
  return (
    <div style={styles.detailWrapper}>
      <div style={styles.detailCard}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <h2 style={{ margin: 0 }}>Информация о книге</h2>
          <button style={styles.buttonSecondary} onClick={onClose}>
            Закрыть
          </button>
        </div>

        {loading && <p>Загрузка...</p>}
        {error && <p style={styles.error}>{error}</p>}

        {book && !loading && !error && (
          <div style={{ marginTop: 12, display: "flex", gap: 16 }}>
            {book.cover_image_url && (
              <img
                src={book.cover_image_url}
                alt={book.title}
                style={{ width: 180, height: 260, objectFit: "cover", borderRadius: 8 }}
              />
            )}
            <div>
              <h3 style={{ marginTop: 0 }}>{book.title}</h3>
              {book.authors?.length > 0 && (
                <p style={{ margin: "4px 0", fontSize: 14 }}>
                  Автор(ы):{" "}
                  {book.authors.map((a, idx) => (
                    <React.Fragment key={a.id}>
                      {idx > 0 && ", "}
                      <Link
                        to={`/authors/${a.id}`}
                        style={{ color: "#2563eb", textDecoration: "none" }}
                      >
                        {a.full_name}
                      </Link>
                    </React.Fragment>
                  ))}
                </p>
              )}
              {book.publisher && (
                <p style={{ margin: "4px 0", fontSize: 14 }}>
                  Издательство: {book.publisher.name}
                </p>
              )}
              <p style={{ margin: "4px 0", fontWeight: 600 }}>
                Цена: {book.price.toFixed(2)} ₽
              </p>
              {book.is_available ? (
                <p style={{ margin: "4px 0", color: "#2e7d32", fontSize: 13 }}>В наличии</p>
              ) : (
                <p style={{ margin: "4px 0", color: "#c62828", fontSize: 13 }}>Нет в наличии</p>
              )}
              {book.description && (
                <p style={{ marginTop: 8, fontSize: 14, lineHeight: 1.4 }}>
                  {book.description}
                </p>
              )}
              {book.genres?.length > 0 && (
                <p style={{ marginTop: 8, fontSize: 13, color: "#4b5563" }}>
                  Жанры: {book.genres.map((g) => g.name).join(", ")}
                </p>
              )}
              {onAddToCart && (
                <button
                  type="button"
                  style={{ ...styles.buttonPrimary, marginTop: 12 }}
                  onClick={() => onAddToCart(book.id)}
                >
                  Добавить в корзину
                </button>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

const styles: { [k: string]: React.CSSProperties } = {
  page: {
    minHeight: "100vh",
    margin: 0,
    fontFamily: "-apple-system, BlinkMacSystemFont, Segoe UI, sans-serif",
    background: "#f5f5f7",
    color: "#111"
  },
  header: {
    padding: "16px 24px",
    background: "#111827",
    color: "#fff",
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center"
  },
  main: {
    maxWidth: 960,
    margin: "24px auto",
    padding: "0 16px"
  },
  card: {
    maxWidth: 400,
    margin: "40px auto",
    padding: 24,
    background: "#fff",
    borderRadius: 12,
    boxShadow: "0 10px 30px rgba(15,23,42,0.12)"
  },
  authWrapper: {
    maxWidth: 500,
    margin: "32px auto"
  },
  authTabs: {
    display: "flex",
    justifyContent: "center",
    gap: 8,
    marginBottom: 12
  },
  tabButton: {
    padding: "6px 12px",
    borderRadius: 999,
    border: "1px solid transparent",
    background: "transparent",
    color: "#4b5563",
    fontSize: 14,
    cursor: "pointer"
  },
  tabButtonActive: {
    borderColor: "#2563eb",
    background: "#2563eb",
    color: "#fff"
  },
  form: {
    display: "flex",
    flexDirection: "column",
    gap: 12,
    marginTop: 8
  },
  label: {
    fontSize: 14,
    display: "flex",
    flexDirection: "column",
    gap: 4
  },
  input: {
    padding: "8px 10px",
    borderRadius: 8,
    border: "1px solid #d1d5db",
    fontSize: 14
  },
  buttonPrimary: {
    padding: "10px 14px",
    borderRadius: 999,
    border: "none",
    background: "#2563eb",
    color: "#fff",
    fontWeight: 600,
    cursor: "pointer",
    marginTop: 8
  },
  buttonSecondary: {
    padding: "8px 12px",
    borderRadius: 999,
    border: "1px solid #9ca3af",
    background: "#fff",
    color: "#111827",
    fontSize: 13,
    cursor: "pointer"
  },
  error: {
    color: "#b91c1c",
    fontSize: 13,
    marginTop: 4
  },
  userInfo: {
    display: "flex",
    alignItems: "center",
    fontSize: 14
  },
  grid: {
    display: "grid",
    gridTemplateColumns: "repeat(auto-fill, minmax(220px, 1fr))",
    gap: 16,
    marginTop: 16
  },
  booksHeader: {
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center",
    gap: 16,
    flexWrap: "wrap"
  },
  searchRow: {
    display: "flex",
    gap: 8,
    alignItems: "center"
  },
  bookCard: {
    background: "#fff",
    borderRadius: 12,
    padding: 12,
    boxShadow: "0 6px 18px rgba(15,23,42,0.06)",
    display: "flex",
    flexDirection: "column",
    textAlign: "left",
    cursor: "pointer",
    border: "1px solid transparent"
  },
  detailWrapper: {
    marginTop: 24
  },
  detailCard: {
    background: "#fff",
    borderRadius: 12,
    padding: 16,
    boxShadow: "0 8px 24px rgba(15,23,42,0.12)"
  }
};


