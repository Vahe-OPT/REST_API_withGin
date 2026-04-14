# 🚀 REST API with Gin (Production-Ready Structure)

A production-ready REST API built with Go using Gin framework.  
The project follows clean architecture principles with layered design, dependency injection, authentication, and testing.

---

## 📌 Tech Stack

- Gin (HTTP framework)
- JWT (Authentication & Authorization)
- MySQL (Required) / MongoDB (optional bonus)
- Google Wire (Dependency Injection)
- Mockery (Mock generation for tests)
- bcrypt (Password hashing)

---

## 📁 Project Structure
.
├── cmd/ # Application entry point
├── internal/
│ ├── controller/ # HTTP handlers (Gin controllers)
│ ├── service/ # Business logic layer
│ ├── dao/ # Data Access Layer (interfaces + implementations)
│ ├── model/ # Data models / structs
│ ├── middleware/ # Auth, logging, validation
│ ├── config/ # Configuration (env, db, etc.)
│ └── wire/ # Dependency Injection setup (Google Wire)
| └── mocks/ # With Mockery lib
├── pkg/ # Shared utilities (JWT, logger, helpers)
├── tests/ # Unit tests (service + dao)
└── README.md


---

## 🔐 Authentication

JWT-based authentication is used for securing endpoints.

### Auth Endpoints

| Method | Endpoint   | Description |
|--------|-----------|-------------|
| POST   | /login    | User login  |
| POST   | /logout   | User logout |

---

## 👤 User Endpoints

| Method | Endpoint      | Description            |
|--------|--------------|------------------------|
| POST   | /users       | Create user            |
| GET    | /users/me    | Get current user       |
| GET    | /users/:id   | Get user by ID         |
| GET    | /users       | Get all users          |

---

## 🔒 Authorization Rules

All endpoints below require authentication:

- /users/me
- /users/:id
- /users

### Access Control Rules

- `/users/:id` and `/users` are restricted:
  - Allowed if user is accessing their own data
  - OR user has `admin` role

---

## ⚙️ Architecture

The project follows a clean layered architecture:
Controller → Service → DAO → Database

### Layer Responsibilities

- **Controller** → Handles HTTP requests/responses (Gin)
- **Service** → Business logic layer
- **DAO** → Database access layer (interface-based)
- **Database** → MySQL (or MongoDB optional)

### Key Principles

- Separation of concerns
- Interface-based DAO for testability
- Dependency Injection using Google Wire
- No direct DB calls in services

---

## 🧪 Testing Strategy

Unit tests are implemented using **Mockery**.

### Tested Layers

- Service layer
- DAO layer

### Test Coverage

- ✅ Success cases  
- ❌ Failure cases  
- 🔒 Unauthorized access handling  

### Testing Rules

- No direct database calls in service tests
- DAO layer is mocked where needed

---

## ✨ Bonus Features

- Request validation middleware
- Password hashing with bcrypt
- Pagination for `/users`
- Structured logging
- Graceful shutdown handling

---

## 🚀 Goal of This Project

This project is designed to demonstrate:

- Production-grade Go backend structure
- Scalable architecture patterns
- Clean separation of layers
- Secure authentication system
- Proper testing practices

---