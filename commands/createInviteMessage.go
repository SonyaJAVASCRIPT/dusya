// Package commands: At least one file in a package should have a package comment
package commands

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

	ticketNumber, err := shared.GetTicketNumber()
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = ds.GuildChannelCreateComplex(interaction.GuildID, discordgo.GuildChannelCreateData{
		Name:     string("Ticket #" + strconv.Itoa(int(*ticketNumber))),
		ParentID: categoryid,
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
}
