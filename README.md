# 🚀 Starter Kit REST API - Go (net/http + sqlc)

[![Go Version](https://img.shields.io/badge/Go-1.25.4-00ADD8?style=flat&logo=go)](https://golang.org/doc/devel/release.html)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Architecture](https://img.shields.io/badge/Architecture-Standard_Go_Layout-purple)](https://github.com/golang-standards/project-layout)
[![Database](https://img.shields.io/badge/PostgreSQL-15-336791?logo=postgresql)](https://www.postgresql.org/)

A production-ready, high-performance RESTful API starter kit built with **Go (Golang)** using the standard `net/http` library and **sqlc** for type-safe SQL generation.

This project eschews heavy ORMs (like GORM) in favor of **raw performance** and **type safety** using `pgx/v5` and `sqlc`. It features a **Standard Go Project Layout**, fully automated **Python-based API testing**, and a robust Docker setup.

---

## ✨ Features

- **⚡ Type-Safe SQL**: Powered by **sqlc**. Write SQL, generate Go code. No runtime reflection overhead.
- **🐘 High Performance DB**: Uses `pgx/v5` driver for maximum PostgreSQL performance.
- **🏗 Standard Go Layout**: Clean separation of concerns (`cmd`, `internal`, `pkg`, `sql`).
- **🔐 Authentication**: Robust JWT implementation (Access & Refresh Tokens).
- **👮 Authorization (RBAC)**: Role-Based Access Control ensuring strict Admin/User permissions.
- **🛡 Security**: Password hashing (Bcrypt), Rate Limiting, and Role Force Override protection.
- **🔍 Advanced Querying**: Built-in support for Pagination, Filtering, Search Scopes, and Dynamic Sorting.
- **📝 Structured Logging**: JSON logging for production, text for dev using `log/slog`.
- **🐳 Docker Ready**: Multi-stage builds with Alpine Linux for tiny images.
- **🔁 Auto-Migrations**: Automatically applies SQL schema on application startup.
- **🧪 Automated Testing**: No Postman needed! Includes a suite of Python scripts for full API testing.

---

## 📂 Project Structure

```text
starter-kit-restapi-gonethttp-sqlc/
├── cmd/api/               # Application entry point
├── internal/
│   ├── config/            # Environment configuration
│   ├── database/          # [GENERATED] Go code by sqlc (Do not edit manually)
│   ├── dto/               # Data Transfer Objects (Request/Response definitions)
│   ├── handlers/          # HTTP Controllers (Transport Layer)
│   ├── middleware/        # Auth, Logger, Rate Limiter, RBAC
│   ├── server/            # Router and Server setup
│   └── services/          # Business Logic Layer
├── pkg/                   # Public Utilities (Hasher, Token, Validator)
├── sql/
│   ├── queries/           # Your raw SQL queries
│   └── schema/            # Your Database Schema (Migrations)
├── api_tests/             # Python scripts for API Testing
├── .env                   # Local Environment variables
├── .env.docker            # Docker Environment variables
├── Dockerfile             # Docker configuration
├── entrypoint.sh          # Docker entry script
└── sqlc.yaml              # Sqlc configuration
```

---

## ⚙️ Configuration

Copy the example environment file and configure it:

```bash
cp .env.example .env
```

**Key Variables (`.env`):**
```properties
PORT=8080
GO_ENV=development

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=starter_kit_db
DB_SSLMODE=disable

# JWT Secrets (Change these!)
JWT_SECRET=super_secret_key_change_me
JWT_ACCESS_EXPIRATION_MINUTES=15
JWT_REFRESH_EXPIRATION_DAYS=7
```

---

## 🏃‍♂️ Getting Started (Local Development)

**We strictly recommend running the project locally first** to understand how `sqlc` and the architecture work before moving to Docker.

### Prerequisites
- **Go** (version 1.25.4 or higher)
- **PostgreSQL** (Installed and running)
- **Python 3.x** (for testing scripts)
- **sqlc** (Optional, only if you want to modify SQL queries)

### 1. Database Setup
Create a PostgreSQL database named `starter_kit_db`.
```bash
# Example using psql
createdb starter_kit_db
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Run the Application
The application includes an **Auto-Migrator**. When you run it for the first time, it will automatically apply the schema located in `sql/schema/`.

```bash
go run cmd/api/main.go
```
*The server will start at `http://localhost:8080`.*

---

## 🐳 Docker Deployment

We use individual Docker commands (without Compose) to simulate a real-world orchestrated environment where the Database and App might run on different nodes.

**Note:** The commands below use `\` for line breaks. If you are using Windows CMD, replace `\` with `^`.

### 1. Create Network 🌐
Create a dedicated network so the App and Database can communicate securely.
```bash
docker network create restapi_gonethttp_sqlc_network
```

### 2. Create Volumes 📦
Create persistent storage for the Database and Media files.
```bash
# Volume for Postgres Data (Preserves DB even if container is deleted)
docker volume create restapi_gonethttp_sqlc_db_data

# Volume for Application Media/Uploads
docker volume create restapi_gonethttp_sqlc_media_volume
```

### 3. Start Database (PostgreSQL) 🐘
Run the Postgres container attached to our network and volume.
```bash
docker run -d \
  --name restapi-gonethttp-sqlc-postgres \
  --network restapi_gonethttp_sqlc_network \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=mysecretpassword \
  -e POSTGRES_DB=starter_kit_db \
  -v restapi_gonethttp_sqlc_db_data:/var/lib/postgresql/data \
  postgres:15-alpine
```

### 4. Setup Environment for Docker 📝
Create a `.env.docker` file. 
**Crucial:** `DB_HOST` must match the Postgres container name (`restapi-gonethttp-sqlc-postgres`).

```properties
PORT=5005
GO_ENV=production
DB_HOST=restapi-gonethttp-sqlc-postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=mysecretpassword
DB_NAME=starter_kit_db
JWT_SECRET=docker_secret_key
```

### 5. Build the App Image 🏗
```bash
docker build -t restapi-gonethttp-sqlc-app .
```

### 6. Run the App Container 🚀
Run the application container. We inject the environment file using `--env-file`.

```bash
docker run -d -p 5005:5005 \
  --env-file .env.docker \
  --network restapi_gonethttp_sqlc_network \
  -v restapi_gonethttp_sqlc_media_volume:/usr/src/app/media \
  --name restapi-gonethttp-sqlc-container \
  restapi-gonethttp-sqlc-app
```

The API is now accessible at `http://localhost:5005`.

---

## 🛠 Docker Management Cheatsheet

Here are useful commands to manage your containers manually:

#### 📜 View Logs
See what's happening inside the container (e.g., checking migrations, errors).
```bash
docker logs -f restapi-gonethttp-sqlc-container
```

#### 🛑 Stop Container
```bash
docker stop restapi-gonethttp-sqlc-container
```

#### ▶️ Start Container
Start the container again (data persists).
```bash
docker start restapi-gonethttp-sqlc-container
```

#### 🗑 Remove Container
Removes the container instance (requires stopping first).
```bash
docker rm restapi-gonethttp-sqlc-container
```

#### 📦 List Volumes
```bash
docker volume ls
```

#### ⚠️ Remove Volume
**WARNING:** This deletes your database data permanently!
```bash
docker volume rm restapi_gonethttp_sqlc_db_data
```

---

## 🧪 API Testing (Automated)

Forget Postman! This project comes with a suite of **Python scripts** to test every endpoint. These scripts automatically handle token storage (`secrets.json`) and chaining requests.

### Setup
1. Ensure Python 3 is installed.
2. Navigate to the `api_tests` directory.
3. Edit `api_tests/utils.py` and ensure `BASE_URL` matches your running server:
   - Local: `http://localhost:8080/v1`
   - Docker: `http://localhost:5005/v1`

### How to Run
Simply run the script file. **No arguments needed.**

**1. Register a User (A-Series):**
```bash
python api_tests/A1.auth_register.py
```

**2. Login (A-Series):**
This saves the Access and Refresh tokens to `secrets.json` for subsequent tests.
```bash
python api_tests/A2.auth_login.py
```

**3. User Management (B-Series):**
*Note: You must be logged in as an Admin to run these.*
```bash
# Create a user (Admin Only)
python api_tests/B1.user_create.py

# List users with Pagination & Filter
python api_tests/B2.user_get_all.py
```

---

## 🧑‍💻 Development Workflow (sqlc)

If you modify the SQL queries in `sql/queries/*.sql`:

1.  Make sure you have `sqlc` installed.
2.  Run the generator:
    ```bash
    sqlc generate
    # or
    go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate
    ```
3.  The Go code in `internal/database/` will be updated automatically.

---

## 📝 License

This project is licensed under the MIT License.