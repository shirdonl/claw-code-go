
package commands

import "claw-go/internal/models"

func List() []models.Command {
    return []models.Command{
        {"summary", "Render summary"},
        {"manifest", "Render manifest"},
        {"subsystems", "List subsystems"},
        {"commands", "List commands"},
        {"tools", "List tools"},
        {"parity-audit", "Run parity check"},
    }
}
