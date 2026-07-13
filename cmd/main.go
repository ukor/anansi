package main

import (
	"github.com/ukor/anansi/config"
	"github.com/ukor/anansi/internal"
)

func main() {
	config.LoadConfig()
	internal.App()
}
