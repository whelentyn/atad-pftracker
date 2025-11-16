package main

import (
	"log"

	"github.com/whelentyn/atad-pftracker/cmd"
	"github.com/whelentyn/atad-pftracker/data"
)

func main() {
	data.InitDB()
	defer data.DB.Close()

	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
