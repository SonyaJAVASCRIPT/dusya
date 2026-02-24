// Package tickets: At least one file in a package should have a package comment
package tickets

import (
	"fmt"
	"os"
	"strconv"

	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/shared"
	"sonyaJavascript.com/mlem/types"
)

func CreateInviteMessage(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	data := interaction.ApplicationCommandData()

	var text string
	for _, opt := range data.Options {
		if opt.Name == types.CreateInviteMessageInput1 {
			text = opt.StringValue()
		}
	}

	err := shared.ReplyToUserEphemeral(ds, interaction, "Oke!")
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = ds.ChannelMessageSendComplex(interaction.ChannelID, &discordgo.MessageSend{
		Content: text,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{discordgo.Button{
					Label:    types.CreateInviteMessageButtonLabel,
					Style:    discordgo.PrimaryButton,
					CustomID: types.CreateInviteMessageButtonID,
				}},
			},
		},
	})
	if err != nil {
		fmt.Println("Interaction error:", err)
	}
}

func CreateTicketChannel(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	var categoryid = os.Getenv("CATEGORY_ID")
	var roleID = os.Getenv("ROLE_ID")

	ticketNumber, err := shared.GetTicketNumber()
	if err != nil {
		fmt.Println(err)
		return
	}

	isExist, err := shared.IfTicketExists(ds, interaction.GuildID, interaction.Member.User.ID)
	if err != nil {
		fmt.Println(err)
		return
	}

	if isExist {
		shared.ReplyToUserEphemeral(ds, interaction, "Your ticket already exists")
		return
	}

	if shared.HasRole(interaction, roleID) {
		shared.ReplyToUserEphemeral(ds, interaction, "Nah")
		return
	}

	ticketChannel, err := ds.GuildChannelCreateComplex(interaction.GuildID, discordgo.GuildChannelCreateData{
		Name:     string("Ticket #" + strconv.Itoa(int(*ticketNumber))),
		ParentID: categoryid,
		Topic:    interaction.Member.User.ID,
		PermissionOverwrites: []*discordgo.PermissionOverwrite{
			{
				ID:   interaction.GuildID,
				Type: discordgo.PermissionOverwriteTypeRole,
				Deny: discordgo.PermissionViewChannel,
			},
			{
				ID:    interaction.Member.User.ID,
				Type:  discordgo.PermissionOverwriteTypeMember,
				Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionReadMessageHistory,
			},
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	err = shared.SaveTicketNumber(*ticketNumber + 1)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = shared.ReplyToUserEphemeral(ds, interaction, "oke!")
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = ds.ChannelMessageSend(ticketChannel.ID, "Не есть грязь с земли")
	if err != nil {
		fmt.Println(err)
		return
	}
}
