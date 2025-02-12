# Go Note - Clean Architecture Backend Service

A backend service for storing simple notes, built with Go using Clean Architecture principles.

## Setup

### Prerequisites

- Go 1.21 or higher
- MongoDB (running locally or remote)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/Leovano99/go-note
cd go-note
```

2. Install dependencies:
```bash
go mod download
```

3. Set environment variables (optional, defaults provided):
```bash
export SERVER_PORT=8080
export MONGO_URI=mongodb://localhost:27017
export MONGO_DB_NAME=go_note
export JWT_SECRET=jwt-secret-key
```

4. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on port 8080 by default.
