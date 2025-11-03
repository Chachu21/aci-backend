# User Management API

A Go backend API for user management with JWT authentication.

## Features

- User CRUD operations
- JWT authentication with refresh tokens
- Password encryption using bcrypt
- Role-based access (admin, user, moderator)
- Password management (change, reset, forgot)
- User status management (active/inactive)

## API Endpoints

### Authentication

- `POST /api/v1/auth/login` - Login user
- `POST /api/v1/auth/refresh` - Refresh access token

### User Management

- `GET /api/v1/users` - Get all users
- `GET /api/v1/users/:id` - Get user by ID
- `GET /api/v1/users/role/:role` - Get users by role
- `POST /api/v1/users` - Create new user
- `PUT /api/v1/users/:id` - Update user info
- `PUT /api/v1/users/:id/status` - Update user status
- `PUT /api/v1/users/:id/password` - Change password
- `PUT /api/v1/users/:id/reset-password` - Reset password (admin)
- `POST /api/v1/users/forgot-password` - Forgot password
- `DELETE /api/v1/users/:id` - Delete user

### Health Check

- `GET /health` - API health status

## Setup

1. Install dependencies:

```bash
go mod tidy
```

2. Set up environment variables:

```bash
cp .env.example .env
# Edit .env with your database and JWT secret
```

3. Set up PostgreSQL database and run migrations:

```bash
# Make sure PostgreSQL is running
# Update DATABASE_URL in .env file
go run cmd/server/main.go
```

## User Model

```json
{
  "id": 1,
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "status": true,
  "role": "user",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

## Authentication

The API uses JWT tokens for authentication. Include the access token in the Authorization header:

```
Authorization: Bearer <access_token>
```

Access tokens expire in 15 minutes. Use the refresh token to get new access tokens.

## Roles

- `admin`: Full access to all operations
- `moderator`: Limited administrative access
- `user`: Basic user access

## Database Schema

The users table includes:

- `id`: Primary key
- `first_name`: User's first name
- `last_name`: User's last name
- `email`: Unique email address
- `password`: Hashed password (bcrypt)
- `status`: Boolean (true = active, false = inactive)
- `role`: User role (admin, user, moderator)
- `created_at`: Creation timestamp
- `updated_at`: Last update timestamp
