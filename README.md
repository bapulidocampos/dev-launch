# dev-launch

Local developer experience tool. Define projects made up of multiple microservices and launch them all with one click — instead of opening N terminals manually.

## What it does

- Define projects with multiple services (name, working directory, command)
- Start/stop all services from a single UI
- Built for local development workflows: `npm start`, `ng serve`, `go run`, etc.

**Not** a replacement for Docker Compose or Kubernetes. Its niche is "start coding in 3 seconds", not "deploy to production".

## Stack

- **Backend**: Go + [Gin](https://github.com/gin-gonic/gin)
- **Frontend**: Angular + Angular Material
- **Persistence**: `config.json` (no database)

## Getting started

### Backend

```bash
cd backend
cp config.example.json config.json
# edit config.json with your projects and services
go run main.go
```

Server runs on `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm start
```

App runs on `http://localhost:4200`.

## Config format

```json
[
  {
    "name": "my-app",
    "basePath": "/path/to/my-app",
    "services": [
      {
        "name": "api",
        "path": "/path/to/my-app/api",
        "command": "go run main.go",
        "enabled": true
      }
    ]
  }
]
```

## License

MIT
