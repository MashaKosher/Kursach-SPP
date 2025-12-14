const API_BASE = import.meta.env.VITE_API_BASE_URL || "http://localhost:3000/api/v1";

export interface LoginResponse {
  user: {
    id: number;
    username: string;
    email: string;
  };
  auth: {
    access_token: string;
    refresh_token: string;
  };
}

export interface Book {
  id: number;
  title: string;
  price: number;
  is_available: boolean;
  cover_image_url?: string;
}

export interface BookDetail {
  id: number;
  title: string;
  isbn?: string;
  description?: string;
  price: number;
  publication_year?: number;
  page_count?: number;
  cover_type?: string;
  cover_image_url?: string;
  stock_quantity: number;
  attributes?: Record<string, unknown>;
  created_at: string;
  is_available: boolean;
  publisher?: {
    id: number;
    name: string;
    description?: string;
  };
  authors: Array<{
    id: number;
    full_name: string;
    biography?: string;
  }>;
  genres: Array<{
    id: number;
    name: string;
    parent_id?: number;
    path?: string;
  }>;
}

export interface Author {
  id: number;
  full_name: string;
  biography?: string;
}

export interface UserProfile {
  id: number;
  username: string;
  email: string;
  first_name: string;
  last_name: string;
  phone?: string;
  created_at: string;
  is_active: boolean;
}

export interface PaginatedBooks {
  items: Book[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface CartItem {
  id: number;
  book_id: number;
  title: string;
  price: number;
  quantity: number;
  added_at: string;
  subtotal: number;
  is_in_stock: boolean;
}

export interface CartResponse {
  items: CartItem[];
  total_amount: number;
  total_items: number;
}

export interface Review {
  id: number;
  user_id: number;
  book_id: number;
  rating: number;
  comment?: string | null;
  created_at: string;
  is_approved: boolean;
}

export interface OrderItem {
  book_id: number;
  title: string;
  quantity: number;
  unit_price: number;
  total_price: number;
}

export interface Order {
  id: number;
  order_number: string;
  total_amount: number;
  status: string;
  shipping_address: Record<string, unknown>;
  created_at: string;
  updated_at: string;
  items: OrderItem[];
}

export interface OrderSummary {
  id: number;
  order_number: string;
  total_amount: number;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface PaginatedOrders {
  items: OrderSummary[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface OrderTracking {
  id: number;
  order_number: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface CreateOrderRequest {
  shipping_address: Record<string, unknown>;
}

export interface PaginatedReviews {
  items: Review[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
  first_name: string;
  last_name: string;
  phone?: string;
}

function makeError(message: string, status?: number): Error & { status?: number } {
  const err = new Error(message) as Error & { status?: number };
  err.status = status;
  return err;
}

export async function login(email: string, password: string): Promise<LoginResponse> {
  const res = await fetch(`${API_BASE}/auth/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ email, password })
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Login failed", res.status);
  }

  return res.json();
}

export async function registerUser(payload: RegisterRequest): Promise<LoginResponse> {
  const res = await fetch(`${API_BASE}/auth/register`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify(payload)
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Registration failed", res.status);
  }

  return res.json();
}

export async function fetchBooks(accessToken: string): Promise<PaginatedBooks> {
  const res = await fetch(`${API_BASE}/books?page=1&page_size=20`, {
    headers: {
      "Authorization": `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load books", res.status);
  }

  return res.json();
}

export async function searchBooks(
  query: string,
  accessToken: string
): Promise<PaginatedBooks> {
  const url = new URL(`${API_BASE}/books/search`);
  url.searchParams.set("q", query);
  url.searchParams.set("page", "1");
  url.searchParams.set("page_size", "20");

  const res = await fetch(url.toString(), {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to search books", res.status);
  }

  return res.json();
}

export async function fetchBookById(
  id: number,
  accessToken: string
): Promise<BookDetail> {
  const res = await fetch(`${API_BASE}/books/${id}`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load book", res.status);
  }

  return res.json();
}

export async function fetchAuthorById(
  id: number,
  accessToken: string
): Promise<Author> {
  const res = await fetch(`${API_BASE}/authors/${id}`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load author", res.status);
  }

  return res.json();
}

export async function fetchAuthorBooks(
  id: number,
  accessToken: string
): Promise<PaginatedBooks> {
  const url = new URL(`${API_BASE}/authors/${id}/books`);
  url.searchParams.set("page", "1");
  url.searchParams.set("page_size", "20");

  const res = await fetch(url.toString(), {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load author books", res.status);
  }

  return res.json();
}

export async function getProfile(accessToken: string): Promise<UserProfile> {
  const res = await fetch(`${API_BASE}/users/profile`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load profile", res.status);
  }

  return res.json();
}

export async function updateProfile(
  accessToken: string,
  payload: { first_name?: string; last_name?: string; phone?: string }
): Promise<UserProfile> {
  const res = await fetch(`${API_BASE}/users/profile`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify(payload)
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to update profile", res.status);
  }

  return res.json();
}

export async function logout(accessToken: string): Promise<void> {
  await fetch(`${API_BASE}/auth/logout`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  }).catch(() => {
    // игнорируем сетевые ошибки при логауте
  });
}

export async function getCart(accessToken: string): Promise<CartResponse> {
  const res = await fetch(`${API_BASE}/cart`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load cart", res.status);
  }

  const raw = await res.json();
  const items = Array.isArray(raw.items) ? raw.items : [];
  return {
    ...raw,
    items
  } as CartResponse;
}

export async function addCartItem(
  accessToken: string,
  bookId: number,
  quantity: number = 1
): Promise<CartItem> {
  const res = await fetch(`${API_BASE}/cart/items`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify({ book_id: bookId, quantity })
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to add to cart", res.status);
  }

  return res.json();
}

export async function updateCartItem(
  accessToken: string,
  itemId: number,
  quantity: number
): Promise<CartItem> {
  const res = await fetch(`${API_BASE}/cart/items/${itemId}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify({ quantity })
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to update cart item", res.status);
  }

  return res.json();
}

export async function deleteCartItem(
  accessToken: string,
  itemId: number
): Promise<void> {
  const res = await fetch(`${API_BASE}/cart/items/${itemId}`, {
    method: "DELETE",
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok && res.status !== 204) {
    const text = await res.text();
    throw makeError(text || "Failed to delete cart item", res.status);
  }
}

export async function clearCart(accessToken: string): Promise<void> {
  const res = await fetch(`${API_BASE}/cart/clear`, {
    method: "DELETE",
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok && res.status !== 204) {
    const text = await res.text();
    throw makeError(text || "Failed to clear cart", res.status);
  }
}

export async function createOrder(
  accessToken: string,
  payload: CreateOrderRequest
): Promise<Order> {
  const res = await fetch(`${API_BASE}/orders`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify(payload)
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to create order", res.status);
  }

  return res.json();
}

export async function fetchOrders(
  accessToken: string
): Promise<PaginatedOrders> {
  const url = new URL(`${API_BASE}/orders`);
  url.searchParams.set("page", "1");
  url.searchParams.set("page_size", "20");

  const res = await fetch(url.toString(), {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load orders", res.status);
  }

  return res.json();
}

export async function fetchOrderById(
  accessToken: string,
  id: number
): Promise<Order> {
  const res = await fetch(`${API_BASE}/orders/${id}`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load order", res.status);
  }

  return res.json();
}

export async function cancelOrder(
  accessToken: string,
  id: number
): Promise<{ id: number; status: string; updated_at: string }> {
  const res = await fetch(`${API_BASE}/orders/${id}/cancel`, {
    method: "PUT",
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to cancel order", res.status);
  }

  return res.json();
}

export async function fetchOrderTracking(
  accessToken: string,
  id: number
): Promise<OrderTracking> {
  const res = await fetch(`${API_BASE}/orders/${id}/tracking`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load tracking", res.status);
  }

  return res.json();
}

export async function fetchBookReviews(
  accessToken: string,
  bookId: number
): Promise<Review[]> {
  const res = await fetch(`${API_BASE}/books/${bookId}/reviews`, {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load reviews", res.status);
  }

  const data = await res.json();
  // Нормализуем ответ - всегда возвращаем массив
  return Array.isArray(data) ? data : [];
}

export async function createBookReview(
  accessToken: string,
  bookId: number,
  payload: { rating: number; comment?: string }
): Promise<Review> {
  const res = await fetch(`${API_BASE}/books/${bookId}/reviews`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify({
      rating: payload.rating,
      comment: payload.comment ?? null
    })
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to create review", res.status);
  }

  return res.json();
}

export async function updateReview(
  accessToken: string,
  reviewId: number,
  payload: { rating: number; comment?: string }
): Promise<Review> {
  const res = await fetch(`${API_BASE}/reviews/${reviewId}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`
    },
    body: JSON.stringify({
      rating: payload.rating,
      comment: payload.comment ?? null
    })
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to update review", res.status);
  }

  return res.json();
}

export async function deleteReview(
  accessToken: string,
  reviewId: number
): Promise<void> {
  const res = await fetch(`${API_BASE}/reviews/${reviewId}`, {
    method: "DELETE",
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok && res.status !== 204) {
    const text = await res.text();
    throw makeError(text || "Failed to delete review", res.status);
  }
}

export async function fetchUserReviews(
  accessToken: string
): Promise<PaginatedReviews> {
  const url = new URL(`${API_BASE}/users/reviews`);
  url.searchParams.set("page", "1");
  url.searchParams.set("page_size", "20");

  const res = await fetch(url.toString(), {
    headers: {
      Authorization: `Bearer ${accessToken}`
    }
  });

  if (!res.ok) {
    const text = await res.text();
    throw makeError(text || "Failed to load user reviews", res.status);
  }

  return res.json();
}


