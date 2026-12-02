package bot_handler

import (
	"fmt"
	"nixie/internal/bot/pkg/command"

	"github.com/bwmarrin/discordgo"
)
    var ID = command.OptionList
func serviceManager(s *discordgo.Session, m *discordgo.MessageCreate, inputedCmdContext command.Context) error {

    
    if len(inputedCmdContext.Options) == 0 {
		return fmt.Errorf("there is no options")
	}
	opt := OptionsTidyUPer()


	
	if inputedCmdContext.Options[0].ID == ID.PING {
		s.ChannelMessageSend(m.ChannelID, "pong!")
		return nil
	}

	return nil
}

func OptionsTidyUPer() []command.OptionBody {
    
}
