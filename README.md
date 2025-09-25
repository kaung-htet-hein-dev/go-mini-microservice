# Go Mini Microservices Project

A mini microservices project built with Go, Echo framework, SQLite, and Docker Compose. This project demonstrates a simple microservices architecture with JWT-based authentication and inter-service communication.

## 🏗️ Architecture Overview

The project consists of two main microservices:

1. **User Service** (Port 8080) - Handles user registration, login, and profile management
2. **Task Service** (Port 8081) - Manages CRUD operations for tasks with JWT validation

Both services use SQLite databases and communicate via JWT tokens for authentication.

```
┌─────────────────┐    ┌─────────────────┐
│   User Service  │    │   Task Service  │
│   (Port 8080)   │    │   (Port 8081)   │
│                 │    │                 │
│ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │   SQLite    │ │    │ │   SQLite    │ │
│ │ (users.db)  │ │    │ │ (tasks.db)  │ │
│ └─────────────┘ │    │ └─────────────┘ │
└─────────────────┘    └─────────────────┘
         │                       │
         └───────────────────────┘
              JWT Token Flow
```

## 🚀 Features

### User Service

- User registration with validation
- User login with JWT token generation
- User profile retrieval
- Password hashing with bcrypt
- Input validation

### Task Service

- Create, Read, Update, Delete (CRUD) tasks
- JWT token validation for all operations
- User-specific task isolation
- Task status management (pending, in_progress, completed)
- Priority levels (low, medium, high)
- Due date management

### Infrastructure

- Docker containerization for both services
- Docker Compose orchestration
- Nginx reverse proxy for API gateway
- Persistent SQLite data storage
- CORS enabled for frontend integration

## 📁 Project Structure

```
go-mini-microservice/
├── user-service/
│   ├── cmd/
│   │   └── main.go                 # User service entry point
│   ├── internal/
│   │   ├── handlers/
│   │   │   └── user.go            # User HTTP handlers
│   │   ├── models/
│   │   │   └── user.go            # User data models
│   │   ├── database/
│   │   │   └── database.go        # Database connection
│   │   ├── middleware/
│   │   │   └── auth.go            # JWT middleware
│   │   └── utils/
│   │       └── auth.go            # JWT utilities
│   ├── Dockerfile
│   └── go.mod
├── task-service/
│   ├── cmd/
│   │   └── main.go                 # Task service entry point
│   ├── internal/
│   │   ├── handlers/
│   │   │   └── task.go            # Task HTTP handlers
│   │   ├── models/
│   │   │   └── task.go            # Task data models
│   │   ├── database/
│   │   │   └── database.go        # Database connection
│   │   ├── middleware/
│   │   │   └── auth.go            # JWT middleware
│   │   └── utils/
│   │       └── auth.go            # JWT utilities
│   ├── Dockerfile
│   └── go.mod
├── nginx/
│   └── nginx.conf                  # Nginx configuration
├── docker-compose.yml              # Docker orchestration
├── API_DOCUMENTATION.md            # Detailed API docs
└── README.md                       # This file
```

## 🛠️ Prerequisites

- [Docker](https://www.docker.com/get-started) (version 20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (version 2.0+)
- [Go](https://golang.org/dl/) (version 1.21+) - for local development

## 🚀 Quick Start

### Using Docker Compose (Recommended)

1. **Clone and navigate to the project:**

   ```bash
   cd /path/to/go-mini-microservice
   ```

2. **Start the services:**

   ```bash
   docker-compose up --build
   ```

3. **Verify the services are running:**

   ```bash
   # Check user service health
   curl http://localhost:8000/health/user

   # Check task service health
   curl http://localhost:8000/health/task
   ```

The services will be available at:

- **API Gateway (Nginx)**: http://localhost:8000
- **User Service**: http://localhost:8080 (direct access)
- **Task Service**: http://localhost:8081 (direct access)

### Local Development

If you prefer to run services locally without Docker:

1. **Run User Service:**

   ```bash
   cd user-service
   go mod tidy
   go run cmd/main.go
   ```

2. **Run Task Service (in another terminal):**
   ```bash
   cd task-service
   go mod tidy
   go run cmd/main.go
   ```

## 🔐 JWT Authentication Flow

1. **User Registration/Login**: User service generates a JWT token
2. **Token Usage**: Task service validates the JWT token for all operations
3. **Shared Secret**: Both services use the same JWT secret for token validation

```mermaid
sequenceDiagram
    participant Client
    participant UserService
    participant TaskService

    Client->>UserService: POST /api/v1/register
    UserService->>Client: User created

    Client->>UserService: POST /api/v1/login
    UserService->>Client: JWT Token

    Client->>TaskService: POST /api/v1/tasks (with JWT)
    TaskService->>TaskService: Validate JWT
    TaskService->>Client: Task created
```

## 🧪 Testing the API

### 1. Register a User

```bash
curl -X POST http://localhost:8000/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "email": "john@example.com",
    "password": "securepassword",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

### 2. Login

```bash
curl -X POST http://localhost:8000/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "password": "securepassword"
  }'
```

Save the token from the response for subsequent requests.

### 3. Create a Task

```bash
curl -X POST http://localhost:8000/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation",
    "priority": "high",
    "due_date": "2025-09-30T17:00:00Z"
  }'
```

### 4. Get All Tasks

```bash
curl -X GET http://localhost:8000/api/v1/tasks \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 🗄️ Database Schemas

### Users Table (User Service)

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(20) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Tasks Table (Task Service)

```sql
CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    priority VARCHAR(10) DEFAULT 'medium',
    user_id INTEGER NOT NULL,
    due_date DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## 🔧 Configuration

### Environment Variables

You can customize the services using these environment variables:

```bash
# JWT Secret (should be the same for both services)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production

# Database paths (for local development)
USER_DB_PATH=users.db
TASK_DB_PATH=tasks.db
```

### Docker Compose Override

Create a `docker-compose.override.yml` file to customize the setup:

```yaml
version: "3.8"

services:
  user-service:
    environment:
      - JWT_SECRET=my-custom-secret-key
    ports:
      - "8080:8080" # Expose for direct access

  task-service:
    environment:
      - JWT_SECRET=my-custom-secret-key
    ports:
      - "8081:8081" # Expose for direct access
```

## 🛡️ Security Considerations

- **JWT Secret**: Change the default JWT secret in production
- **Password Hashing**: Uses bcrypt with cost 14
- **Input Validation**: All endpoints validate input data
- **CORS**: Configured for frontend integration
- **Authentication**: Task service validates all requests

## 📊 Monitoring and Health Checks

Both services provide health check endpoints:

```bash
# Via Nginx gateway
curl http://localhost:8000/health/user
curl http://localhost:8000/health/task

# Direct access
curl http://localhost:8080/health
curl http://localhost:8081/health
```

## 🔄 Development Workflow

1. **Make changes** to the Go code
2. **Rebuild and restart** services:
   ```bash
   docker-compose down
   docker-compose up --build
   ```
3. **Test** the API endpoints
4. **Check logs** for debugging:
   ```bash
   docker-compose logs user-service
   docker-compose logs task-service
   ```

## 📝 API Documentation

For detailed API documentation with request/response examples, see [API_DOCUMENTATION.md](API_DOCUMENTATION.md).

## 🐛 Troubleshooting

### Common Issues

1. **Port already in use**:

   ```bash
   # Stop existing containers
   docker-compose down

   # Check for processes using ports 80, 8080, 8081
   lsof -i :80,8080,8081
   ```

2. **Database permission issues**:

   ```bash
   # Reset volumes
   docker-compose down -v
   docker-compose up --build
   ```

3. **JWT token issues**:
   - Ensure both services use the same JWT_SECRET
   - Check token expiration (24 hours by default)
   - Verify Authorization header format: `Bearer <token>`

### Logs

View service logs:

```bash
# All services
docker-compose logs

# Specific service
docker-compose logs user-service
docker-compose logs task-service
docker-compose logs nginx
```

## 🚀 Production Deployment

For production deployment:

1. **Update JWT Secret**: Use a strong, random secret
2. **Use PostgreSQL**: Replace SQLite with PostgreSQL for better scalability
3. **Add SSL/TLS**: Configure HTTPS with proper certificates
4. **Environment Variables**: Use proper secret management
5. **Health Checks**: Configure proper health checks and monitoring
6. **Load Balancing**: Scale services horizontally as needed

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [Echo Framework](https://echo.labstack.com/) - High performance, extensible, minimalist Go web framework
- [GORM](https://gorm.io/) - The fantastic ORM library for Golang
- [JWT-Go](https://github.com/golang-jwt/jwt) - Go implementation of JSON Web Tokens
- [SQLite](https://www.sqlite.org/) - Self-contained, serverless database engine
