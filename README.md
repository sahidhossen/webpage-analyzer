# Webpage Analyzer

## Overview

A web application that analyzes a given webpage URL and returns information such as HTML version, page title, headings summary, links overview, and presence of a login form.

---

## Features

- Analyze a webpage by URL input
- Detect HTML version (HTML5, XHTML, HTML4, Unknown)
- Extract page title
- Count headings by level (h1–h6)
- Identify internal and external links, including inaccessible ones
- Detect if the page contains a login form
- Graceful error handling with HTTP status and descriptive messages

---

## Tech Stack

- Backend: Go (Golang)
- Frontend: React with Vite
- Database: SQLite
- Containerization: Docker & Docker Compose

---

## Build and Deployment Instructions

### Prerequisites

- Docker and Docker Compose installed
- Git

### Steps

1. **Clone the repository**

    ```bash
   git clone https://github.com/sahidhossen/webpage-analyzer.git
   cd webpage-analyzer
    ```

2. **Build and run using Docker Compose**

   This will build and start both backend and frontend services:

   ```bash
   docker compose up --build
   ```

3. **Access the application**

   * Frontend UI: [http://localhost:5173](http://localhost:5173)
   * Backend API: [http://localhost:8082](http://localhost:8082)

4. **Stop the services**

   ```bash
   docker compose down
   ```

### Development

* Backend:

  * Source in `./backend`
  * Use `make build` to compile locally
  * Use `make run` and it will runs on port 8082

* Frontend:

  * Source in `./frontend`
  * `npm install` or `yarn install` it will installed depedencies
  * Use `npm run dev` or `yarn dev`
  * Runs on port 3000

---
|| Please follow the [NOTES.md](./NOTES.md) for feature list and future improvements.