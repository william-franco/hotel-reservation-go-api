# REST JSON examples — Hotel Reservation Go API

Sample bodies for Postman, Insomnia, or `curl`. Base paths:

- Docker Compose: `http://localhost:8093`
- `go run ./cmd/api`: `http://localhost:8080`

All JSON requests use header `Content-Type: application/json`. Authenticated routes use `Authorization: Bearer <token>`.

**Development admin:** `admin@example.com` / `admin123456`.

**Dates:** use `YYYY-MM-DD`. `check_out` is **exclusive** (half-open stay: nights = days from `check_in` up to but not including `check_out`).

## Suggested order

1. Health
2. Admin login → create room
3. Client register
4. Create reservation
5. Client reservation history

---

### GET `/health`

**Auth:** public

**Response (200):**

```json
{
  "status": "ok"
}
```

---

### POST `/api/v1/auth/admin/login`

**Auth:** public

**Request:**

```json
{
  "email": "admin@example.com",
  "password": "admin123456"
}
```

**Response (200):** `token`, `role`: `admin`, `user`.

---

### POST `/api/v1/rooms`

**Auth:** admin

**Request:**

```json
{
  "room_number": "101",
  "bed_count": 2,
  "nightly_price_cents": 15000,
  "description": "Suite with city view"
}
```

**Response (201):** room with `id`, `nightly_price_cents`.

---

### POST `/api/v1/auth/client/register`

**Auth:** public

**Request:**

```json
{
  "name": "Client",
  "email": "client@example.com",
  "password": "secret123",
  "phone": "11999999999",
  "cep": "01310100",
  "number": "1"
}
```

**Response (201):** `token`, `role`: `client`, `user`.

---

### POST `/api/v1/reservations`

**Auth:** client

**Request:**

```json
{
  "room_id": 1,
  "check_in": "2026-12-10",
  "check_out": "2026-12-13"
}
```

**Response (201):**

```json
{
  "id": 1,
  "room_id": 1,
  "check_in": "2026-12-10",
  "check_out": "2026-12-13",
  "nights": 3,
  "total_price_cents": 45000
}
```

(`total_price_cents` = `nights * nightly_price_cents` at booking time.)

---

### GET `/api/v1/clients/me/reservations`

**Auth:** client

**Response (200):** list of reservations for the authenticated client.

---

### GET `/api/v1/address/cep/01310100`

**Auth:** public

**Response (200):** ViaCEP address payload.