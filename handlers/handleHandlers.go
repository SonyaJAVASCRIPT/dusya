// Package handlers: Why golang lsp ask me for at least one comment per package xDD
package handlers

import (
	"github.com/bwmarrin/discordgo"
)

func HandleIntents(ds *discordgo.Session) {
	ds.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages
}

func HandleHandlers(ds *discordgo.Session) {
	ds.AddHandler(InteractionCreateHandle)
}
