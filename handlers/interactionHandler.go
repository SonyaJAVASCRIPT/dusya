package handlers

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/commands"
	"sonyaJavascript.com/mlem/types"
)

func InteractionCreateHandle(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if interaction.Type != discordgo.InteractionApplicationCommand && interaction.Type != discordgo.InteractionMessageComponent {
		return
	}

	switch interaction.Type {
	case discordgo.InteractionApplicationCommand:
		switch interaction.ApplicationCommandData().Name {
		case types.CreateInviteMessage:
			fmt.Println("mlem")
			commands.CreateInviteMessage(ds, interaction)
		}

	case discordgo.InteractionMessageComponent:
		switch interaction.MessageComponentData().CustomID {
		case types.CreateInviteMessageButtonID:
			commands.CreateTicketChannel(ds, interaction)
		}
	}
}
