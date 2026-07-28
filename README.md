# Go JWT Authentication Example

A simple REST API demonstrating JWT (JSON Web Token) authentication in Go using the standard `net/http` package and `github.com/golang-jwt/jwt/v5`.

## Features

- JWT Authentication
- Login endpoint
- Protected endpoint
- Authentication middleware
- Custom JWT claims
- Environment-based configuration
- Clean project structure
- Easy to extend with PostgreSQL, RBAC, and Refresh Tokens

---

## Project Structure

```
go-jwt-auth/
│
├── cmd/
│   └── server/
├── internal/
│   ├── config/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── router/
│   └── security/
├── .env
├── go.mod
└── README.md
```

---

## Requirements

- Go 1.24+
- Git

---

## Install

```bash
git clone https://github.com/waliedAfro/go-microservice-jwt-auth.git

cd go-jwt-auth
```

Install dependencies:

```bash
go mod tidy
```

---

## Environment Variables

Create a `.env` file:

```env
SERVER_PORT=8080
JWT_SECRET=super-secret-32-byte-long-key!!
TOKEN_EXPIRATION=15
```

---

## Run

```bash
go run ./cmd/server
```

Server starts at:

```
http://localhost:8080
```

---

## API Endpoints

### Login

```
POST /login
```

Request

```json
{
    "username":"walied",
    "password":"password123"
}
```

Response

```json
{
    "token":"<jwt-token>"
}
```

---

### Protected Endpoint

```
GET /protected
```

Header

```
Authorization: Bearer <jwt-token>
```

Response

```json
{
    "message":"Welcome, alice!",
    "role":"admin",
    "expires":"2026-07-28T10:30:00Z"
}
```

---

## Testing with curl

Login

```bash
curl -X POST http://localhost:8080/login \
-H "Content-Type: application/json" \
-d "{\"username\":\"alice\",\"password\":\"password123\"}"
```

Protected

```bash
curl http://localhost:8080/protected \
-H "Authorization: Bearer YOUR_TOKEN"
```

---

## Next Improvements

- PostgreSQL user repository
- Password hashing with bcrypt
- Refresh Tokens
- Role-Based Access Control (RBAC)
- Access & Refresh Token rotation
- Token revocation (blacklist)
- Structured logging
- Configuration management
- Unit and integration tests
- Docker support
- CI/CD pipeline

---

## License

MIT