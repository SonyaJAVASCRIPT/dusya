package handlers

import (
	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/features/tickets"
	"sonyaJavascript.com/mlem/features/tickets/actions"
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
			tickets.CreateInviteMessage(ds, interaction)
		case types.TicketActionsName:
			actions.CreateTicketActionsMessage(ds, interaction)
		}

	case discordgo.InteractionMessageComponent:
		switch interaction.MessageComponentData().CustomID {
		case types.CreateInviteMessageButtonID:
			tickets.CreateTicketChannel(ds, interaction)
		case types.TicketApproveButtonID:
			actions.ApproveTicket(ds, interaction)
		case types.TicketRejectButtonID:
			actions.RejectTicket(ds, interaction)
		}
	}
}
