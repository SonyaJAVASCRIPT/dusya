package shared

import (
	"slices"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func IfTicketExists(ds *discordgo.Session, guildID string, userID string) (bool, error) {
	channels, err := ds.GuildChannels(guildID)
	if err != nil {
		return false, err
	}
	for _, channel := range channels {
		if channel.Topic == userID {
			return true, nil
		}
	}
	return false, nil
}

func HasRole(interaction *discordgo.InteractionCreate, roleID string) bool {
	return slices.Contains(interaction.Member.Roles, roleID)
}

func IsTicketChannel(ds *discordgo.Session, interaction *discordgo.InteractionCreate) (bool, error) {
	channel, err := ds.Channel(interaction.ChannelID)
	if err != nil {
		return false, err
	}

	if !strings.HasPrefix(channel.Name, "ticket-") {
		return false, nil
	}

	_, err = ds.User(channel.Topic)
	if err != nil {
		return false, nil
	}

	return true, nil
}
