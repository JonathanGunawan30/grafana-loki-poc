# Rately RESTful API

A simple RESTful API for product ratings and reviews, built with Go following Clean Architecture principles and utilizing the Fiber v3 framework.

## Features
- **User Management**: Simple registration and retrieval of users.
- **Product Management**: Full CRUD operations for products.
- **Review System**: Manage product reviews, allowing users to share their experiences and ratings.
- **Security**:
    - **API Key Authentication**: Required via `X-API-Key` header for protected actions.
    - **Ownership Protection**: Users can only access and modify their own products and reviews (checked via `X-User-ID` header).
- **Input Validation**: Strict validation for all requests to ensure data integrity.
- **Environment-based configuration**: Flexible configuration management using Viper and `.env` files.
- **Structured Logging**: Comprehensive logging using Logrus for better observability.

## Tech Stack
- **Language**: Go 1.26.2
- **Framework**: [Fiber v3](https://docs.gofiber.io/)
- **Database**: MySQL with [GORM](https://gorm.io/)
- **Logging**: [Logrus](https://github.com/sirupsen/logrus)
- **Configuration**: [Viper](https://github.com/spf13/viper)
- **Validation**: [Go Playground Validator](https://github.com/go-playground/validator)
- **Containerization**: Docker & Docker Compose
- **Testing**: JetBrains HTTP Client (`.http` files)

## Prerequisites
- Go 1.26.2 or later
- MySQL Database
- Docker & Docker Compose (optional, for containerized setup)
- `golang-migrate` (optional, for manual migrations)

## Setup

### 1. Environment Configuration
Create a `.env` file based on `.env.example`:
```bash
cp .env.example .env
```
Update the `.env` file with your preferred database credentials and `X_API_KEY`.

### 2. Running with Docker (Recommended)
You can spin up the entire environment (App + MySQL) using Docker:
```bash
make docker-up
```
To stop the containers:
```bash
make docker-down
```

### 3. Local Development
If you prefer running locally:

**a. Database Setup**:
Ensure MySQL is running and create the database specified in your `.env`. Run migrations:
```bash
make migrate-up
```

**b. Run the Application**:
```bash
make run
```
The server will start on port `3000` (default).

## Makefile Commands
- `make run`: Run the application.
- `make build`: Build the binary to `bin/rately`.
- `make tidy`: Tidy Go modules.
- `make migrate-up`: Run up migrations.
- `make migrate-down`: Run down migrations.
- `make migrate-create name=migration_name`: Create a new migration.
- `make docker-up`: Start environment with Docker Compose.
- `make docker-down`: Stop and remove Docker containers.

## Testing
Manual testing can be done using the JetBrains HTTP Client:
- Open `test/manual-test.http`.
- Configure the `@api_key` and `@user_id` variables.
- Run requests directly from your IDE.

## API Documentation
The API specification is available in `docs/api.json`.

### Endpoints:

#### Users
- `POST /api/users/register` - Register a new user
- `GET /api/users` - Get all users

#### Products (Protected actions require `X-API-Key` & `X-User-ID`)
- `GET /api/products` - List all products
- `GET /api/products/{productID}` - Get product details
- `GET /api/products/{productID}/reviews` - List reviews for a specific product
- `POST /api/products` - Create a new product
- `PUT /api/products/{productID}` - Update a product
- `DELETE /api/products/{productID}` - Delete a product

#### Reviews (Protected actions require `X-API-Key` & `X-User-ID`)
- `GET /api/reviews/{reviewID}` - Get review details
- `POST /api/reviews` - Create a new review
- `PUT /api/reviews/{reviewID}` - Update a review
- `DELETE /api/reviews/{reviewID}` - Delete a review
