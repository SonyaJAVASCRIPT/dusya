package features

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"sonyaJavascript.com/mlem/types"
)

func RegisterCommands(ds *discordgo.Session) {
	_, err := ds.ApplicationCommandCreate(ds.State.User.ID, "1459937657831424133", &discordgo.ApplicationCommand{
		Name:        types.CreateInviteMessage,
		Description: types.CreateInviteMessageDescription,
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionString,
				Name:        types.CreateInviteMessageInput1,
				Description: types.CreateInviteMessageDescriptionInput1,
				Required:    true,
			},
		},
	})
	if err != nil {
		fmt.Println("Can't create a create_message command:", err)
	}

	_, err = ds.ApplicationCommandCreate(ds.State.User.ID, "1459937657831424133", &discordgo.ApplicationCommand{
		Name:        types.TicketActionsName,
		Description: types.TicketActionsDescription,
	})
	if err != nil {
		fmt.Println("Can't create a create_message command:", err)
	}
}
