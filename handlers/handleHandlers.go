// Package handlers: Why golang lsp ask me for at least one comment per package xD
package handlers

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func HandleCommands(ds *discordgo.Session) {
	_, err := ds.ApplicationCommandCreate(ds.State.User.ID, "1459937657831424133", &discordgo.ApplicationCommand{
		Name:        "create_invite_message",
		Description: "Mlem",
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionString,
				Name:        "text",
				Description: "text",
				Required:    true,
			},
		},
	})
	if err != nil {
		fmt.Println("Can't create a create_message command:", err)
	}
}

func HandleIntents(ds *discordgo.Session) {
	ds.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages
}

func HandleHandlers(ds *discordgo.Session) {
	ds.AddHandler(InteractionCreateHandle)
}
