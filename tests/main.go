package main

import (
	"fmt"
	"os"

	"colors"
)

func main() {
	// --- Using the new Printf function ---
	// The Printf function now expects the text to be formatted as the first argument,
	// and the style codes as a second argument which should be a string slice.
	// This is a simple example.
	// You might use fmt.Sprintf with Colorize for more complex formatting.
	fmt.Printf("A message with a %s part.\n", colors.Sprint("colorful", colors.FgCyan))

	// --- Using the new Color struct for complex styles ---
	infoStyle := colors.NewColor().
		WithFg(colors.FgBlue).
		WithBg(colors.BgWhite).
		WithStyle(colors.Bold, colors.Underline)

	// To use the Color struct, you pass its internal codes to the printing functions.
	colors.Println("Styled with a reusable Color struct!", infoStyle.fg, infoStyle.bg, infoStyle.styles[0], infoStyle.styles[1])
	fmt.Println()

	// --- 256-Color and True Color examples ---
	// 256-Color (code 0-255)
	colors.Println("This text is in color code 140.", colors.Color256(140))
	colors.Println("This has a background of color code 196.", colors.BgColor256(196))
	fmt.Println()

	// True Color (RGB)
	colors.Println("This is a custom RGB color.", colors.TrueColor(255, 105, 180))
	colors.Println("This has a background of a custom RGB color.", colors.BgTrueColor(128, 0, 128))
	fmt.Println()

	// --- Using the convenience functions ---
	fmt.Println(colors.Info("This is an informational message."))
	fmt.Println(colors.Success("This operation was successful!"))
	fmt.Println(colors.Warning("Warning: something might be wrong."))
	fmt.Fprintln(os.Stderr, colors.Error("Fatal Error: program terminated."))
	fmt.Println()

	// --- Demonstrating the DisableColors flag ---
	colors.Println("This line is colored.", colors.FgGreen, colors.Bold)
	colors.DisableColors = true
	colors.Println("This line is NOT colored because the flag is set.", colors.FgGreen, colors.Bold)
	fmt.Println()

	// --- Using fmt.Fprintf with new functions
	fmt.Fprintf(os.Stdout, "This is a %s message to stdout.\n", colors.Warning("warning"))
}

