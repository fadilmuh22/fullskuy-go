package main

import (
	"github.com/fadilmuh22/fullskuy/config"
	"github.com/fadilmuh22/fullskuy/internal"
)

func main() {
	config.Init()
	internal.StartServer()
}
