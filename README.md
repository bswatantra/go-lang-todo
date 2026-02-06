# Modular Go TODO API

A clean, modular TODO application built with Go, following the Repository-Service-Handler pattern. Features thread-safe in-memory storage and live-reload development support.

## 🚀 Features
- **Modular Architecture**: Clear separation of concerns.
- **Full CRUD Support**: Create, Read, Update (Toggle), and Delete TODOs.
- **Thread-Safe**: Uses `sync.RWMutex` for safe concurrent access.
- **Live Reload**: Automatic restarts on file changes using `air`.

## 📁 Project Structure
```text
.
├── cmd/
│   └── server/          # Application entry point
│       └── main.go      # Dependency wiring
├── internal/
│   ├── handler/         # HTTP interface layer
│   ├── model/           # Data definitions (Todo struct)
│   ├── repository/      # Data access layer (In-memory)
│   └── service/         # Business logic layer
├── .air.toml            # Live-reload configuration
├── go.mod               # Go module definition
└── README.md            # You are here!
```

## 🛠️ Getting Started

### Prerequisites
- Go 1.18+ (tested with 1.25)
- [Air](https://github.com/air-verse/air) (for live reload)

### Running the Server

#### Option 1: Live Reload (Recommended)
This will automatically restart the server whenever you save a file:
```bash
~/go/bin/air
```

#### Option 2: Standard Go Run
```bash
go run cmd/server/main.go
```

The server will start on [http://localhost:8000](http://localhost:8000).

---

## 🗄️ Database Configuration
The application supports multiple databases via environment variables. Create a `.env` file based on `.env.example`.

### Supported Databases:
1.  **SQLite** (Default)
    ```env
    DB_TYPE=sqlite
    DB_DSN=todo.db
    ```
2.  **MySQL**
    ```env
    DB_TYPE=mysql
    DB_DSN="user:password@tcp(127.0.0.1:3306)/todo_app?charset=utf8mb4&parseTime=True&loc=Local"
    ```
3.  **PostgreSQL**
    ```env
    DB_TYPE=postgres
    DB_DSN="host=localhost user=todo password=todo dbname=todo port=5432 sslmode=disable TimeZone=UTC"
    ```

---

## 📡 API Endpoints

| Method | Endpoint      | Description           |
| :---   | :---          | :---                  |
| `GET`  | `/`           | Health check/Welcome  |
| `GET`  | `/todos`      | List all TODOs        |
| `POST` | `/todos`      | Create a new TODO     |
| `GET`  | `/todos/{id}` | Get a specific TODO   |
| `PUT`  | `/todos/{id}` | Toggle TODO status    |
| `DELETE`| `/todos/{id}` | Delete a TODO         |

---

## 🧪 Quick Test (Curl)

**1. Health Check**
```bash
curl http://localhost:8000/
```

**2. Create a TODO**
```bash
curl -X POST -H "Content-Type: application/json" -d '{"title": "Learn Go"}' http://localhost:8000/todos
```

**3. List TODOs**
```bash
curl http://localhost:8000/todos
```

**4. Toggle Status (Completed)**
```bash
curl -X PUT http://localhost:8000/todos/1
```

**5. Delete a TODO**
```bash
curl -X DELETE http://localhost:8000/todos/1
```

---

## 📮 Postman
A Postman collection is included for easy testing:
- **File**: `Todo-App.postman_collection.json`
- **How to use**:
    1. Open Postman.
    2. Click **Import**.
    3. Drag and drop the `Todo-App.postman_collection.json` file.
    4. Run the requests!

---

## 🏗️ Design Pattern
This project uses a layered architecture:
1.  **Handler**: Manages HTTP requests/responses and routing.
2.  **Service**: Contains business logic (app-specific rules).
3.  **Repository**: Abstracts data storage (currently in-memory, but easily switchable to a DB).
4.  **Model**: Shared data structures.
