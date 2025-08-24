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

    // Use the OopsField function for structured logging
    logger.Error("Operation failed", oopszap.OopsField("error", err))
}
```

## Features

- Implements `zapcore.ObjectMarshaler` for structured logging
- Preserves all OopsError context, tags, traces, and metadata
- Provides helper function `OopsField()` for easy integration
- Compatible with all zap logger configurations