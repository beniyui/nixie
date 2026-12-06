package bot_handler

import (
	"fmt"
	"nixie/internal/bot/pkg/commandORIGIN"

	"github.com/bwmarrin/discordgo"
)

var ID = commandORIGIN.OptionIDlist

func serviceManager(s *discordgo.Session, m *discordgo.MessageCreate, inputc commandORIGIN.Context) error {

	if len(inputc.Options) == 0 {
		return fmt.Errorf("there is no options")
	}
	opt := OptionsTidyUPer(inputc)

	if opt[0].ID == ID.PING {
		s.ChannelMessageSend(m.ChannelID, "pong!")
		return nil
	}

	return nil
}

func OptionsTidyUPer(commandORIGIN.Context) []commandORIGIN.OptionBody {
	return []commandORIGIN.OptionBody{
		commandORIGIN.OptIDlist.PING,
		// Add other fields as necessary
	}
}
