package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"

	"sonyaJavascript.com/mlem/features"
	"sonyaJavascript.com/mlem/handlers"
)

func initSession() (*discordgo.Session, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("can't load a .env file: %w", err)
	}
	ds, err := discordgo.New("Bot " + os.Getenv("DISCORD_SECRET_TOKEN"))
	if err != nil {
		return nil, fmt.Errorf("can't create a discord session: %w", err)
	}

	err = ds.Open()
	if err != nil {
		return nil, fmt.Errorf("can't open a discord session: %w", err)
	}

	features.RegisterCommands(ds)

	handlers.HandleIntents(ds)
	handlers.HandleHandlers(ds)

	fmt.Println("Bot is now running. Press CTRL-C to exit.")

	return ds, nil
}

func main() {
	ds, err := initSession()
	if err != nil {
		fmt.Println(err)
		return
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	ds.Close()
}
