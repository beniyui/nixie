package bot_handler

import (
	"nixie/internal/bot/pkg/command"

	"github.com/bwmarrin/discordgo"
)

func handler(s *discordgo.Session, m *discordgo.MessageCreate) error {
	rdr := command.NewReader()
	rdr.TriggerWords = []string{"nixie", "ニキシ", "にきし", "ねえさん"}
	rdr.TriggerPrefixes = []string{"n!"}
	cmd, err := rdr.Read(m.ContentWithMentionsReplaced())
	if err != nil {
		return err
	}
	if !cmd.TriggerDetected{
		return nil
	}
	
	err = serviceManager(s, m, cmd)
	if err != nil {
		return err
	}

	return nil
}
