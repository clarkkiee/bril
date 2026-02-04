# Bril

[brɪl]

**Bril** is a structured error handling library for Go that transforms chaotic error management into an elegant, observable, and API-ready experience.


[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)

[//]: # ([![License]&#40;https://img.shields.io/badge/License-MIT-blue.svg&#41;]&#40;LICENSE&#41;)

---

> 👓 **Fun Fact:** The name **Bril** comes from the Dutch word *"bril"*, which means **glasses** in English. Just as glasses help someone see the world more clearly, Bril helps developers see clearly what's happening in their system when errors occur — bringing focus and clarity to the chaos of error handling.

---

## 🎯 Why Bril?

Traditional Go error handling is powerful but often leads to:
- **Scattered error context** — losing crucial debugging information as errors bubble up
- **Inconsistent API responses** — different error formats across endpoints
- **Invisible errors** — no stack traces, no fingerprints, no observability
- **Boilerplate code** — repetitive error wrapping and handling logic

**Bril solves all of this** by providing a unified error type with rich metadata, automatic stack capture, and seamless framework integration.

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🏷️ **Error Codes** | Classify errors with stable, machine-readable codes (`NOT_FOUND`, `VALIDATION_ERROR`, etc.) |
| ⚠️ **Severity Levels** | Categorize impact: `info`, `warning`, `error`, `critical` |
| 📍 **Automatic Stack Traces** | Capture full call stacks at error creation |
| 🔑 **Contextual Metadata** | Attach key-value pairs for debugging (`user_id`, `operation`, etc.) |
| 🔒 **Error Fingerprinting** | Generate unique SHA-1 fingerprints for error deduplication and tracking |
| 🎣 **Hooks System** | Execute custom logic (logging, alerting) when errors are created |
| 🌐 **Framework Adapters** | Ready-to-use middleware for Gin, Fiber, and Echo |
| 🛡️ **Panic Recovery** | Gracefully handle panics and convert them to structured errors |
| 🐛 **Debug Mode** | Expose detailed error info in development, hide in production |

---

## 📦 Installation

```bash
go get github.com/clarkkiee/bril
```

---

## 🚀 Quick Start

### Basic Usage

```go
package main

import (
    "errors"
    "fmt"

    "github.com/clarkkiee/bril/bril"
)

func main() {
    // Initialize with debug mode for development
    bril.Init(bril.Config{Debug: true})

    // Wrap any error with rich metadata
    err := bril.Wrap(
        errors.New("database connection failed"),
        bril.CodeInternal,
        bril.SeverityCritical,
        bril.WithStatus(500),
        bril.WithContext("database", "postgres"),
        bril.WithContext("host", "localhost:5432"),
    )

    fmt.Println("Message:", err.Error())       // database connection failed
    fmt.Println("Code:", err.Code())           // INTERNAL_ERROR
    fmt.Println("Severity:", err.Severity())   // critical
    fmt.Println("Fingerprint:", err.Fingerprint()) // unique hash
}
```

---

## 🏷️ Error Codes

Bril provides predefined error codes for common scenarios:

| Code | Use Case |
|------|----------|
| `CodeNotFound` | Resource doesn't exist |
| `CodeInternal` | Unexpected server errors |
| `CodeValidation` | Invalid input/request data |
| `CodeUnauthorized` | Authentication required |
| `CodeForbidden` | Insufficient permissions |
| `CodeTimeout` | Operation timed out |
| `CodeConflict` | Resource conflict (duplicate, etc.) |

---

## ⚠️ Severity Levels

Categorize the impact of errors for better observability:

| Severity | When to Use |
|----------|-------------|
| `SeverityInfo` | Informational, non-breaking issues |
| `SeverityWarning` | Potential problems, degraded experience |
| `SeverityError` | Failures that need attention |
| `SeverityCritical` | System-wide failures, panics |

---

## 🔑 Contextual Metadata

Attach debugging context to any error:

```go
err := bril.Wrap(
    originalErr,
    bril.CodeValidation,
    bril.SeverityWarning,
    bril.WithStatus(400),
    bril.WithContext("field", "email"),
    bril.WithContext("value", "invalid-email"),
    bril.WithContext("user_id", 12345),
)

// Access context
ctx := err.Context() // map[string]any{"field": "email", ...}
```

---

## 🎣 Hooks System

Execute custom logic whenever an error is created:

```go
// Register a logging hook
bril.RegisterHook(func(e *bril.Error) {
    log.Printf("[%s] %s (fingerprint: %s)", 
        e.Severity(), 
        e.Error(), 
        e.Fingerprint(),
    )
})

// Register an alerting hook for critical errors
bril.RegisterHook(func(e *bril.Error) {
    if e.Severity() == bril.SeverityCritical {
        alerting.SendPagerDuty(e.Fingerprint(), e.Error())
    }
})
```

> **Note:** Hooks run synchronously and are panic-safe. Keep them fast and non-blocking.

---

## 🔒 Error Fingerprinting

Each error gets a unique SHA-1 fingerprint based on:
- Error code
- Source file
- Function name

This enables:
- **Deduplication** — Group identical errors in your monitoring tools
- **Tracking** — Monitor error frequency over time
- **Alerting** — Alert on new error types

```go
err := bril.Wrap(someErr, bril.CodeInternal, bril.SeverityError)
fmt.Println(err.Fingerprint()) // "a3f2b8c9d4e5..."
```

---

## 🌐 Framework Integration

### Gin

```go
import (
    ginadapter "github.com/clarkkiee/bril/adapters/gin"
    "github.com/gin-gonic/gin"
)

func main() {
    bril.Init(bril.Config{Debug: true})

    r := gin.New()
    r.Use(ginadapter.RecoveryMiddleware()) // Handles panics
    r.Use(ginadapter.ErrorMiddleware())    // Handles c.Error()

    r.GET("/users/:id", func(c *gin.Context) {
        // Return structured errors
        c.Error(bril.Wrap(
            errors.New("user not found"),
            bril.CodeNotFound,
            bril.SeverityWarning,
            bril.WithStatus(404),
        ))
    })

    r.Run(":8080")
}
```

### Fiber

```go
import (
    fiberadapter "github.com/clarkkiee/bril/adapters/fiber"
    "github.com/gofiber/fiber/v3"
)

func main() {
    bril.Init(bril.Config{Debug: true})

    app := fiber.New(fiber.Config{
        ErrorHandler: fiberadapter.ErrorHandler(),
    })

    app.Get("/error", func(c fiber.Ctx) error {
        return bril.Wrap(
            errors.New("something went wrong"),
            bril.CodeInternal,
            bril.SeverityError,
            bril.WithStatus(500),
        )
    })

    app.Listen(":3000")
}
```

### Echo

```go
import (
    echoadapter "github.com/clarkkiee/bril/adapters/echo"
    "github.com/labstack/echo/v5"
)

func main() {
    bril.Init(bril.Config{Debug: true})

    e := echo.New()
    e.HTTPErrorHandler = echoadapter.CustomErrorHandler()

    e.GET("/error", func(c *echo.Context) error {
        return bril.Wrap(
            errors.New("validation failed"),
            bril.CodeValidation,
            bril.SeverityWarning,
            bril.WithStatus(400),
        )
    })

    e.Start(":8080")
}
```

---

## 🌍 API Response Format

Bril automatically generates consistent JSON responses:

**Production Mode** (`Debug: false`):
```json
{
    "message": "user not found",
    "code": "NOT_FOUND",
    "severity": "warning"
}
```

**Debug Mode** (`Debug: true`):
```json
{
    "message": "user not found",
    "code": "NOT_FOUND",
    "severity": "warning",
    "file": "/app/handlers/user.go",
    "line": 42,
    "trace": [
        {"function": "handlers.GetUser", "file": "/app/handlers/user.go", "line": 42},
        {"function": "gin.(*Context).Next", "file": "/go/pkg/gin/context.go", "line": 192}
    ],
    "context": {
        "user_id": 12345,
        "operation": "fetch_user"
    }
}
```

---

## 🛠️ Utility Functions

### Check Error Code

```go
if bril.Is(err, bril.CodeNotFound) {
    // Handle not found
}
```

### Extract Bril Error

```go
if be := bril.From(err); be != nil {
    log.Printf("Bril error: %s (code: %s)", be.Error(), be.Code())
}
```

---

## 📁 Project Structure

```
bril/
├── bril/                   # Core library
│   ├── error.go            # Error type and codes
│   ├── wrap.go             # Error wrapping
│   ├── options.go          # Functional options
│   ├── context.go          # Context metadata
│   ├── stack.go            # Stack trace capture
│   ├── fingerprint.go      # Error fingerprinting
│   ├── hook.go             # Hook system
│   ├── expose.go           # API response generation
│   └── config.go           # Configuration
├── adapters/
│   ├── gin/                # Gin middleware
│   ├── fiber/              # Fiber middleware
│   └── echo/               # Echo middleware
└── examples/
    ├── basic/              # Basic usage example
    ├── gin/                # Gin integration example
    ├── fiber/              # Fiber integration example
    └── echo/               # Echo integration example
```

---

## 🤝 Contributing

Contributions are welcome! Feel free to:
- Open issues for bugs or feature requests
- Submit pull requests
- Improve documentation

---

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

