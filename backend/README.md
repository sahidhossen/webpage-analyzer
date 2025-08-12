## Tech Stack

- Backend: Go (Golang)
- Database: SQLite
- Containerization: Docker & Docker Compose

# Build & Deployment Steps
1.  **Install depedecies:**
    ```bash
    go mod tidy
    ```
2.  **Create and update .env file:** You can rename `example.env` to `.env`
3.  **Start Server:**
    ```bash
    make run
    ```
4.  **Run unit test:**
    ```bash
    make test
    ```
5.  **Run unit test:**
    ```bash
    make test
    ```
5.  **Linting:**
    ```bash
    make lint
    ```