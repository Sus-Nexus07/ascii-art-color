package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art-color/ascii"
)

func main() {
	// Grab all arguments after the program name
	args := os.Args[1:]

	// Only accept 1, 2, or 3 arguments — anything else is invalid
	if len(args) < 1 || len(args) > 3 {
		fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
		return
	}

	// Default values — color and substring are empty unless the user provides them
	color := ""
	substring := ""
	input := ""

	// Route to the correct behavior based on how many arguments were passed
	switch len(args) {
	case 1:
		// If the single argument looks like a flag, it's malformed — missing the input string
		if strings.HasPrefix(args[0], "--color=") {
			fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
			return
		}
		// No color flag — just render the string as-is
		input = args[0]
	case 2:
		// Expect: --color=<color> "string"
		// Validate that the first argument is a correctly formatted color flag
		if !strings.HasPrefix(args[0], "--color=") {
			fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
			return
		}
		// Extract the color value by stripping the "--color=" prefix
		color = strings.TrimPrefix(args[0], "--color=")
		input = args[1]

		// Catch empty color value e.g. --color= with nothing after it
		if color == "" {
			fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
			return
		}
	case 3:
		// Expect: --color=<color> <substring> "string"
		// Validate the color flag format
		if !strings.HasPrefix(args[0], "--color=") {
			fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
			return
		}
		// Extract color, substring to color, and the full input string
		color = strings.TrimPrefix(args[0], "--color=")
		substring = args[1]
		input = args[2]

		// Catch empty color value e.g. --color= with nothing after it
		if color == "" {
			fmt.Println("Usage: go run . [OPTION] [STRING]  EX: go run . --color=<color> <substring to be colored> \"something\"")
			return
		}
	}
	// Exit silently if input is an empty string
	if input == "" {
		return
	}
	// Exit silently if input contains only whitespace characters
	if strings.TrimSpace(input) == "" {
		return
	}
	// Load the default banner file (standard.txt)
	bannerName := "standard"

	bannerMap, err := ascii.ReadBanner(bannerName)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	// Route to the appropriate render function based on whether a color was requested
	if color == "" {
		// No color flag — render plain ASCII art
		output, err := ascii.Render(input, bannerMap)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Print(output)
	} else {
		// Color flag provided — render ASCII art with color applied
		output, err := ascii.RenderWithColor(input, substring, color, bannerMap)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Print(output)
	}
}
