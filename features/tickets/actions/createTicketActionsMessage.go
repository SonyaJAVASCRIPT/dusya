// Package actions: I hate this rule
package actions

import (
	"fmt"
	"os"

	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/shared"
	"sonyaJavascript.com/mlem/types"
)

func CreateTicketActionsMessage(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	isTicketChannel, err := shared.IsTicketChannel(ds, interaction)
	if err != nil {
		fmt.Println(err)
		return
	}
	if !isTicketChannel {
		err := shared.ReplyToUserEphemeral(ds, interaction, "Not in ticket channel")
		if err != nil {
			fmt.Println(err)
		}
		return
	}

	err = shared.ReplyToUserEphemeral(ds, interaction, "Oke!")
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = ds.ChannelMessageSendComplex(interaction.ChannelID, &discordgo.MessageSend{
		Content: "Your decision",
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{discordgo.Button{
					Label:    types.TicketApproveButtonLabel,
					Style:    discordgo.PrimaryButton,
					CustomID: types.TicketApproveButtonID,
				},
					discordgo.Button{
						Label:    types.TicketApproveButtonLabel,
						Style:    discordgo.DangerButton,
						CustomID: types.TicketRejectButtonID,
					}},
			},
		},
		Flags: discordgo.MessageFlagsEphemeral,
	})
	if err != nil {
		fmt.Println("Interaction error:", err)
	}
}

func ApproveTicket(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	channel, err := ds.Channel(interaction.ChannelID)
	if err != nil {
		return
	}

	err = ds.GuildMemberRoleAdd("1459937657831424133", channel.Topic, os.Getenv("ROLE_ID"))
	if err != nil {
		shared.ReplyToUserEphemeral(ds, interaction, "Can't add a verified role")
		return
	}

	err = deleteChannel(ds, interaction.ChannelID)
	if err != nil {
		shared.ReplyToUserEphemeral(ds, interaction, "Can't delete a channel")
		return
	}
}

func RejectTicket(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	err := deleteChannel(ds, interaction.ChannelID)
	if err != nil {
		shared.ReplyToUserEphemeral(ds, interaction, "Can't delete a channel: "+err.Error())
	}
}

func deleteChannel(ds *discordgo.Session, channelID string) error {
	_, err := ds.ChannelDelete(channelID)
	return err
}
