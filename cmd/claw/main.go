
package main

import (
    "fmt"
    "os"
    "claw-go/internal/app"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: claw <command> [--limit N]")
        return
    }
    app.Run(os.Args[1:])
}
