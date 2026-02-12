// Package commands: At least one file in a package should have a package comment
package commands

import "github.com/bwmarrin/discordgo"

func CreateInviteMessage(ds *discordgo.Session, interaction *discordgo.InteractionCreate) {
	data := interaction.ApplicationCommandData()
	var text string
	for _, opt := range data.Options {
		if opt.Name == "text" {
			text = opt.StringValue()
		}
	}

	err := ds.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: text,
		},
	})
	if err != nil {
		println("Interaction error:", err)
	}
}
