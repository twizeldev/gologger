# gologger

A small, dependency-free Go logging package with console output, daily log files, configurable log levels, timezone support and automatic retention cleanup.

## Features

- DEBUG, INFO, SUCCESS, WARN and ERROR levels.
- Writes to the console and a daily `.log` file.
- Configurable log directory and minimum level.
- Configurable IANA timezone (defaults to `Europe/London`).
- Automatic removal of dated log files older than the configured retention period.
- Safe for concurrent logging calls.
- Both a package-level default logger and independently created logger instances.
- Uses only the Go standard library.

## Installation

```sh
go get github.com/twizeldev/gologger
```

## Quick start

```go
package main

import (
    "log"
    "time"

    "github.com/twizeldev/gologger"
)

func main() {
    err := logger.Init(logger.Config{
        Directory:       "logs",
        Level:           "DEBUG",
        Timezone:        "Europe/London",
        RetentionDays:   7,
        CleanupInterval: 6 * time.Hour,
    })
    if err != nil {
        log.Fatalf("initialise logger: %v", err)
    }
    defer func() {
        if err := logger.Close(); err != nil {
            log.Printf("close logger: %v", err)
        }
    }()

    logger.Debug("DATABASE", "Connecting to database")
    logger.Info("API", "Server started")
    logger.Success("APPLICATION", "Startup completed")
    logger.Warn("DOWNLOAD", "Retrying download")
    logger.Error("DATABASE", "Connection failed", "reason", "timeout")
}
```

## Configuration

All fields are optional; zero values use these defaults:

| Field             | Default         | Description                                                                            |
| ----------------- | --------------- | -------------------------------------------------------------------------------------- |
| `Directory`       | `logs`          | Directory for daily log files.                                                         |
| `Level`           | `INFO`          | Minimum output level. Accepts `DEBUG`, `INFO`, `SUCCESS`, `WARN`/`WARNING` or `ERROR`. |
| `Timezone`        | `Europe/London` | IANA timezone used for timestamps, filenames and retention.                            |
| `RetentionDays`   | `7`             | Number of days of dated log files to retain.                                           |
| `CleanupInterval` | `6 * time.Hour` | How often the cleanup worker runs.                                                     |

The level order is DEBUG, INFO/SUCCESS, WARN, ERROR. SUCCESS has its own output label and shares INFO's filtering rank.

## Independent logger instances

You can create more than one logger with separate configurations instead of using the package-level default:

```go
appLogger, err := logger.New(logger.Config{
    Directory: "logs/application",
    Level:     "INFO",
})
if err != nil {
    return err
}
defer appLogger.Close()

appLogger.Info("APPLICATION", "Application started")
```

Call `Close` when an instance is no longer needed. It stops that instance's background cleanup worker. Logging calls after closing are ignored.

## API

Package-level functions use the default logger installed by `logger.Init(config)`:

- `logger.Debug(process, message, details...)`
- `logger.Info(process, message, details...)`
- `logger.Success(process, message, details...)`
- `logger.Warn(process, message, details...)`
- `logger.Error(process, message, details...)`
- `logger.Default()` returns the default `*Logger` and panics if it has not been initialised.
- `logger.Close()` closes and clears the default logger.

The same logging methods, plus `Flush` and `Close`, are available on an independently created `*Logger`. `Flush` currently does nothing because each log entry is written synchronously and its file is closed before the call returns.

## Development

Run the test suite with:

```sh
go test ./...
```

Run the race detector with:

```sh
go test -race ./...
```

## Licence

This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**.

You may use, modify, and distribute this software under the terms of the AGPL-3.0 licence.

See the [LICENSE](LICENSE) file for the full licence text.

For more information, visit the [GNU AGPL v3.0](https://www.gnu.org/licenses/agpl-3.0.html).
