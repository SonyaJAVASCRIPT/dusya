package handlers

import (
	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/commands"
)

func InteractionCreateHandle(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if interaction.Type != discordgo.InteractionApplicationCommand {
		return
	}
	switch interaction.ApplicationCommandData().Name {
	case "create_invite_message":
		commands.CreateInviteMessage(ds, interaction)
	}
}

