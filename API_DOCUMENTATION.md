# API Documentation

## User Service API

Base URL: `http://localhost:8080/api/v1` (or `http://localhost:8000/api/v1` via nginx)

### Authentication

The User Service handles user registration and authentication. It generates JWT tokens that are used by the Task Service.

### Endpoints

#### 1. Register User

- **Method**: `POST`
- **Path**: `/register`
- **Description**: Register a new user
- **Request Body**:

```json
{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "securepassword",
  "first_name": "John",
  "last_name": "Doe"
}
```

- **Response** (201):

```json
{
  "id": 1,
  "username": "johndoe",
  "email": "john@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "created_at": "2025-09-25T10:30:00Z"
}
```

#### 2. Login User

- **Method**: `POST`
- **Path**: `/login`
- **Description**: Login with username and password
- **Request Body**:

```json
{
  "username": "johndoe",
  "password": "securepassword"
}
```

- **Response** (200):

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "johndoe",
    "email": "john@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "created_at": "2025-09-25T10:30:00Z"
  }
}
```

#### 3. Get Profile

- **Method**: `GET`
- **Path**: `/profile`
- **Description**: Get current user profile (requires JWT token)
- **Headers**:
  - `Authorization: Bearer <jwt_token>`
- **Response** (200):

```json
{
  "id": 1,
  "username": "johndoe",
  "email": "john@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "created_at": "2025-09-25T10:30:00Z"
}
```

#### 4. Health Check

- **Method**: `GET`
- **Path**: `/health`
- **Description**: Check service health
- **Response** (200):

```json
{
  "status": "ok",
  "service": "user-service"
}
```

---

## Task Service API

Base URL: `http://localhost:8081/api/v1` (or `http://localhost:8000/api/v1` via nginx)

### Authentication

All Task Service endpoints require a valid JWT token from the User Service.

**Headers Required**:

```
Authorization: Bearer <jwt_token>
```

### Endpoints

#### 1. Create Task

- **Method**: `POST`
- **Path**: `/tasks`
- **Description**: Create a new task
- **Request Body**:

```json
{
  "title": "Complete project documentation",
  "description": "Write comprehensive API documentation for the microservices project",
  "priority": "high",
  "due_date": "2025-09-30T17:00:00Z"
}
```

- **Response** (201):

```json
{
  "id": 1,
  "title": "Complete project documentation",
  "description": "Write comprehensive API documentation for the microservices project",
  "status": "pending",
  "priority": "high",
  "user_id": 1,
  "due_date": "2025-09-30T17:00:00Z",
  "created_at": "2025-09-25T10:30:00Z",
  "updated_at": "2025-09-25T10:30:00Z"
}
```

#### 2. Get All Tasks

- **Method**: `GET`
- **Path**: `/tasks`
- **Description**: Get all tasks for the authenticated user
- **Response** (200):

```json
[
  {
    "id": 1,
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation for the microservices project",
    "status": "pending",
    "priority": "high",
    "user_id": 1,
    "due_date": "2025-09-30T17:00:00Z",
    "created_at": "2025-09-25T10:30:00Z",
    "updated_at": "2025-09-25T10:30:00Z"
  }
]
```

#### 3. Get Task by ID

- **Method**: `GET`
- **Path**: `/tasks/{id}`
- **Description**: Get a specific task by ID
- **Response** (200):

```json
{
  "id": 1,
  "title": "Complete project documentation",
  "description": "Write comprehensive API documentation for the microservices project",
  "status": "pending",
  "priority": "high",
  "user_id": 1,
  "due_date": "2025-09-30T17:00:00Z",
  "created_at": "2025-09-25T10:30:00Z",
  "updated_at": "2025-09-25T10:30:00Z"
}
```

#### 4. Update Task

- **Method**: `PUT`
- **Path**: `/tasks/{id}`
- **Description**: Update a specific task
- **Request Body** (all fields optional):

```json
{
  "title": "Complete project documentation - Updated",
  "status": "in_progress",
  "priority": "medium"
}
```

- **Response** (200):

```json
{
  "id": 1,
  "title": "Complete project documentation - Updated",
  "description": "Write comprehensive API documentation for the microservices project",
  "status": "in_progress",
  "priority": "medium",
  "user_id": 1,
  "due_date": "2025-09-30T17:00:00Z",
  "created_at": "2025-09-25T10:30:00Z",
  "updated_at": "2025-09-25T10:35:00Z"
}
```

#### 5. Delete Task

- **Method**: `DELETE`
- **Path**: `/tasks/{id}`
- **Description**: Delete a specific task
- **Response** (200):

```json
{
  "message": "Task deleted successfully"
}
```

#### 6. Health Check

- **Method**: `GET`
- **Path**: `/health`
- **Description**: Check service health
- **Response** (200):

```json
{
  "status": "ok",
  "service": "task-service"
}
```

---

## Data Models

### User Model

```json
{
  "id": "integer (auto-generated)",
  "username": "string (unique, required, 3-20 chars)",
  "email": "string (unique, required, valid email)",
  "password": "string (hashed, min 6 chars)",
  "first_name": "string (required)",
  "last_name": "string (required)",
  "created_at": "datetime (auto-generated)",
  "updated_at": "datetime (auto-generated)"
}
```

### Task Model

```json
{
  "id": "integer (auto-generated)",
  "title": "string (required, 1-200 chars)",
  "description": "string (optional, max 1000 chars)",
  "status": "string (pending|in_progress|completed, default: pending)",
  "priority": "string (low|medium|high, default: medium)",
  "user_id": "integer (required, foreign key)",
  "due_date": "datetime (optional)",
  "created_at": "datetime (auto-generated)",
  "updated_at": "datetime (auto-generated)"
}
```

---

## Error Responses

All endpoints return consistent error responses:

### 400 Bad Request

```json
{
  "error": "Invalid request body"
}
```

### 401 Unauthorized

```json
{
  "error": "Invalid token"
}
```

### 404 Not Found

```json
{
  "error": "Task not found"
}
```

### 409 Conflict

```json
{
  "error": "User with this username or email already exists"
}
```

### 500 Internal Server Error

```json
{
  "error": "Failed to create user"
}
```
