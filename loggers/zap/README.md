# Zap Logger Integration

This package provides integration between `oops.OopsError` and the Zap logging library.

## Usage

```go
package main

import (
    "github.com/samber/oops"
    oopszap "github.com/samber/oops/loggers/zap"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    err := oops.
        Code("example_error").
        In("auth").
        With("user_id", 123).
        Errorf("something went wrong")

    // Use the OopsError function for structured logging
    logger.Error("Operation failed", oopszap.OopsError("error", err))

    // Override EncodeAttr for specific fields
    oopszap.EncodeAttr = func(enc zapcore.ObjectEncoder, key string, value any) bool {
        // Sensitive information redaction
        if key == "password" || key == "email" {
            enc.AddString(key, "<redacted>")
            return true
        }
        // No replacement occurred
        return false
    }
}
```

## Features

- Implements `zapcore.ObjectMarshaler` for structured logging
- Preserves all OopsError context, tags, traces, and metadata
- Provides helper function `OopsField()` for easy integration
- Compatible with all zap logger configurations
