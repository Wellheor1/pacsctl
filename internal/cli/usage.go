package cli

import (
	"fmt"
	"io"
)

const usageText = "Usage: pacsctl [command] [arguments]"

func PrintUsage(writer io.Writer) {
	_, _ = fmt.Fprintln(writer, usageText)
}
