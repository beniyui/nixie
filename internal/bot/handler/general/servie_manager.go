package handler

import (
	"fmt"
	"nixie/internal/bot/pkg/command"

	"github.com/bwmarrin/discordgo"
)

func serviceManager(s *discordgo.Session, m *discordgo.MessageCreate, cmd command.Context) error {
    s.ChannelMessageSend(m.ChannelID,"serviceManagerが起動。")
    switch len(cmd.Options) {
	case 0:
		return fmt.Errorf("there is no options")
	case 1:
		if cmd.Options[0].ID == command.PING {
			s.ChannelMessageSend(m.ChannelID, "pong!")
			return nil
		}
	default:
	    return fmt.Errorf("1 more options")
	}
	return nil
}
