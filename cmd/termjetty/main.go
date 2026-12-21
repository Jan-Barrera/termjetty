package main

import "github.com/Jan-Barrera/termjetty/internal/launcher"

func main() {
	if err := launcher.Run(); err != nil {
		println("Error:", err.Error())
	}
}