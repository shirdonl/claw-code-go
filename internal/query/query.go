
package query

import (
    "fmt"
    "claw-go/internal/commands"
    "claw-go/internal/manifest"
    "claw-go/internal/tools"
)

func Summary() string {
    return fmt.Sprintf("Total subsystems: %d", len(manifest.LoadSubsystems()))
}

func Manifest() string {
    out := ""
    for _, s := range manifest.LoadSubsystems() {
        out += s.Name + "\n"
    }
    return out
}

func Commands(limit int) string {
    list := commands.List()
    out := ""
    for i, c := range list {
        if limit > 0 && i >= limit { break }
        out += c.Name + "\n"
    }
    return out
}

func Tools(limit int) string {
    list := tools.List()
    out := ""
    for i, t := range list {
        if limit > 0 && i >= limit { break }
        out += t.Name + "\n"
    }
    return out
}
