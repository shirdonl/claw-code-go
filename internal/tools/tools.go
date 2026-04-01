
package tools

import "claw-go/internal/models"

func List() []models.Tool {
    return []models.Tool{
        {"search", "Search tool"},
        {"exec", "Execute command"},
        {"http", "HTTP request tool"},
    }
}
