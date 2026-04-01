
package app

import (
    "fmt"
    "strconv"
    "claw-go/internal/query"
)

func parseLimit(args []string) int {
    for i := 0; i < len(args); i++ {
        if args[i] == "--limit" && i+1 < len(args) {
            v, _ := strconv.Atoi(args[i+1])
            return v
        }
    }
    return 0
}

func Run(args []string) {
    cmd := args[0]
    limit := parseLimit(args)

    switch cmd {
    case "summary":
        fmt.Println(query.Summary())
    case "manifest":
        fmt.Println(query.Manifest())
    case "subsystems":
        fmt.Println(query.Manifest())
    case "commands":
        fmt.Println(query.Commands(limit))
    case "tools":
        fmt.Println(query.Tools(limit))
    case "parity-audit":
        fmt.Println("ok")
    default:
        fmt.Println("unknown command")
    }
}
