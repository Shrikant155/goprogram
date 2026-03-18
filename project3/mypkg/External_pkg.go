package mypkg

import (
	"fmt"

	"github.com/fatih/color"
)

func Exter_pkg_demo() {
	color.Red("Error: Something went wrong!")
	color.Green("Success: Everything is fine!")
	color.Yellow("Warning: Be careful next time.")

	// Mix colors with fmt
	bold := color.New(color.FgCyan, color.Bold).SprintFunc()
	fmt.Println("Hello,", bold("Cloud DevOps Engineer!"))
}
