# 🔐 Authentication Service API

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Framework-Chi-00AB66)
![MongoDB](https://img.shields.io/badge/Database-MongoDB-47A248?logo=mongodb&logoColor=white)
![JWT](https://img.shields.io/badge/Auth-JWT-black?logo=jsonwebtokens)
![Docker](https://img.shields.io/badge/Docker-Supported-2496ED?logo=docker&logoColor=white)
![Status](https://img.shields.io/badge/Status-Completed-brightgreen)

A **RESTful Authentication Service** built using **Golang**, **Chi Router**, and **MongoDB**. This project implements JWT authentication, password hashing, middleware-based authorization, and role-based access control using a layered architecture.

---

# 📖 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Architecture](#-architecture)
- [API Endpoints](#-api-endpoints)
- [Request & Response](#-request--response)
- [Running the Project](#-running-the-project)
- [Testing](#-testing)
- [Future Improvements](#-future-improvements)
- [Author](#-author)

---

# 📌 Overview

This project provides a centralized authentication service for user registration, login, and protected API access.

It uses JWT for stateless authentication, bcrypt for secure password hashing, and middleware for access control.

---

# ✨ Features

- 🔑 User Signup & Login
- 🔒 Password Hashing using bcrypt
- 🎟️ JWT Generation & Validation
- 🛡️ Authentication Middleware
- 👥 Role-Based Access Control (RBAC)
- 🗄️ MongoDB Integration
- 📝 Structured Logging using Zap
- 🐳 Docker & Docker Compose

---

# 🚀 Tech Stack

| Technology | Purpose |
|------------|---------|
| Go | Programming Language |
| Chi | HTTP Router |
| MongoDB | Database |
| JWT | Authentication |
| bcrypt | Password Hashing |
| Zap | Structured Logging |
| Docker | Containerization |
| Postman | API Testing |

---

# 📂 Project Structure

```text
AUTHENTICATION_API/
│
├── cmd/api/
│   ├── main.go
│   ├── api.go
│   ├── handler.go
│   ├── middleware.go
│   ├── errors.go
│   └── json.go
│
├── internal/
│   ├── auth/
│   ├── models/
│   ├── repository/
│   ├── service/
│   └── storage/
│
├── Dockerfile
├── compose.yaml
├── .air.toml
├── go.mod
└── README.md
```

---

# 🏗️ Architecture

```text
             HTTP Request
                  │
                  ▼
              Chi Router
                  │
                  ▼
              HTTP Handler
                  │
                  ▼
               Service
                  │
             ┌────┴────┐
             ▼         ▼
       Authenticator Repository
                         │
                         ▼
                      MongoDB
```

### Responsibilities

- **Handler:** Handles HTTP requests and responses.
- **Service:** Contains application business logic.
- **Authenticator:** Handles JWT and password operations.
- **Repository:** Performs MongoDB operations.

---

# 🌐 API Endpoints

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| GET | `/users/version` | API Version | Public |
| POST | `/users/signup` | Register User | Public |
| POST | `/users/login` | User Login | Public |
| GET | `/admin/users` | Get All Users | Admin |
| GET | `/admin/user/{id}` | Get User | Authenticated |

---

# 📥 Request & Response

### Signup / Login

**POST** `/users/signup`

```json
{
    "username": "adarsh",
    "email": "adarsh@example.com",
    "password": "password123"
}
```

### Successful Response

```json
{
    "data": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Authentication Header

```http
Authorization: Bearer <access_token>
```

---

# ⚙️ Running the Project

### Clone the repository

```bash
git clone https://github.com/adarshteli1/Auth-Service-API.git
cd Auth-Service-API
```

### Configure `.env`

```env
ADDR=:8000
mongo_uri=mongodb://root:example@mongo:27017/?authSource=admin
JWT_SECRET=your-secret-key
```

### Run using Docker

```bash
docker compose up --build
```

Server starts at:

```text
http://localhost:8000
```

---

# 🧪 Testing

The API was tested using **Postman**.

- ✅ User Signup & Login
- ✅ Password Verification
- ✅ JWT Generation & Validation
- ✅ Protected Route Access
- ✅ Admin Authorization
- ✅ Unauthorized Access

---

# 📈 Future Improvements

- Refresh Token Renewal & Rotation
- Unit & Integration Tests
- Swagger/OpenAPI Documentation
- Rate Limiting
- Graceful Shutdown

---

# 👨‍💻 Author

**Adarsh Teli**

Backend Engineering Portfolio Project

Built as part of a hands-on Golang Backend Engineering journey.