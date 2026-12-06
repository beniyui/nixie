package main

import (
	"nixie/internal/config"
	"nixie/internal/handler"
)


func main() {
	s := config.ServerList
	handler.Run(config.Context{ServerID: s.DENSU.ID})
}
