package handler

import (
	"nixie/internal/bot/pkg/command"

	"github.com/bwmarrin/discordgo"
)

func handler(s *discordgo.Session, m *discordgo.MessageCreate) error {
	rdr := command.NewReader()
	rdr.TriggerWords = []string{"nixie", "ニキシ", "にきし", "ねえさん"}
	rdr.TriggerPrefixes = []string{"n!"}
	
	hasTrigger, cmd, err := rdr.Read(m.ContentWithMentionsReplaced())
	if !hasTrigger {
		return nil
	}
	if err != nil {
		return err
	}
	
	err = serviceManager(s, m, cmd)
	if err != nil {
		return err
	}

	return nil
}
