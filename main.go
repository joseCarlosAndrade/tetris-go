package main

import (
	"github.com/joseCarlosAndrade/tetris-go/screen"
)

func main() {

	screen := screen.NewScreen()

	screen.InitScreen()
	defer screen.Exit()

	screen.StartGame()
	
}