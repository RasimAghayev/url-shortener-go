# url-shortener-go

![Views](https://hits.sh/github.com/RasimAghayev/url-shortener-go.svg?label=views&color=00add8)

A Go URL shortener service with REST API.

## Overview

This project provides a high-performance URL shortener service built with Go 1.22. It includes a REST API for creating and managing short URLs, with support for custom aliases, expiration, and analytics.

## Stack

- Go 1.22+
- Standard library (net/http)
- Go modules for dependency management

## Project Structure

```
url-shortener-go/
├── cmd/
│   └── server/             # Main application entry point
├── internal/
│   ├── handler/            # HTTP handlers
│   ├── service/            # Business logic
│   ├── repository/         # Data storage layer
│   └── model/              # Data models
├── pkg/                    # Reusable packages
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── .github/
│   ├── workflows/          # GitHub Actions CI/CD
│   ├── ISSUE_TEMPLATE/     # Issue templates
│   └── dependabot.yml      # Dependabot configuration
├── .gitlab-ci.yml          # GitLab CI configuration
└── README.md               # This file
```

## Getting Started

### Prerequisites

- Go 1.22+

### Installation

```bash
# Clone the repository
git clone https://github.com/RasimAghayev/url-shortener-go.git
cd url-shortener-go

# Download dependencies
go mod download

# Build the application
go build -o url-shortener ./cmd/server

# Run the server
./url-shortener
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/shorten | Create a short URL |
| GET | /:code | Redirect to original URL |
| GET | /api/urls/:code | Get URL info and analytics |
| DELETE | /api/urls/:code | Delete a short URL |
| GET | /health | Health check |

## Request/Response Examples

### Create Short URL

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/url", "custom_alias": "my-link"}'
```

Response:
```json
{
  "short_url": "http://localhost:8080/my-link",
  "original_url": "https://example.com/very/long/url",
  "code": "my-link",
  "created_at": "2024-01-01T00:00:00Z",
  "expires_at": null
}
```

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the MIT License - see [LICENSE](LICENSE) for details.

## Support

See [SUPPORT.md](SUPPORT.md) for support options and resources.

## Security

See [SECURITY.md](SECURITY.md) for our security policy and vulnerability reporting process.