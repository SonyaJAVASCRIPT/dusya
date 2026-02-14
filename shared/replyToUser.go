// Package shared: just provides some basic shared logic across all app
package shared

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func ReplyToUserEphemeral(ds *discordgo.Session, interaction *discordgo.InteractionCreate, message string) error {
	err := ds.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: message,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})

	if err != nil {
		fmt.Println("Interaction error:", err)
	}
	return err
}
