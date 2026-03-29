package main

import (
	"fmt"
	config "krwasa/config/generated"
	"krwasa/model"
	"krwasa/routes"
	"net/http"

	"github.com/bwmarrin/discordgo"
	"github.com/xySaad/trail"
)

//go:generate cfgo
func main() {
	cfg := config.GetConfig()

	discord, err := discordgo.New("Bot " + cfg.Discord.Token)
	if err != nil {
		panic(err)
	}

	router := trail.New(model.NewContext(discord))
	router.Add("GET /discord", routes.Discord)
	router.Add("GET /", routes.Entry)

	fmt.Println("listening on:", cfg.Address)
	err = http.ListenAndServe(cfg.Address, router)
	if err != nil {
		panic(err)
	}
}
