package cli

import (
	"fmt"
	"io"
)

const usageText = "Usage: pacsctl [command] [arguments]"

func PrintUsage(writer io.Writer) {
	fmt.Fprintln(writer, usageText)
}
