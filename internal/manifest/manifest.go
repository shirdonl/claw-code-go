
package manifest

import "claw-go/internal/models"

func LoadSubsystems() []models.Subsystem {
    return []models.Subsystem{
        {"commands", "Command system"},
        {"tools", "Tool system"},
        {"runtime", "Runtime system"},
        {"plugins", "Plugin pipeline"},
        {"providers", "LLM providers"},
        {"mcp", "MCP registry"},
    }
}
