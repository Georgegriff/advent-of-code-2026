package colors

import "fmt"

type Color string

const (
	Reset  Color = "\033[0m"
	Purple Color = "\033[35m"
	Green  Color = "\033[32m"
	Red    Color = "\033[31m"
	Yellow Color = "\033[33m"
	Blue   Color = "\033[34m"
	Orange Color = "\033[38;5;208m"
	Pink   Color = "\033[38;5;201m"
	Cyan   Color = "\033[36m"
	Gray   Color = "\033[90m"
)

func Paint(color Color, text string) string {
	return fmt.Sprintf("%s%s%s", color, text, Reset)
}
