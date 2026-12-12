package main

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// Parse Discord message to extract score
func ParseScoreFromMessage(msg *discordgo.Message) (*Score, error) {
	switch msg.Type {
	case discordgo.MessageTypeDefault,
		discordgo.MessageTypeReply:
		score, err := ParseScoreFromContent(msg.Content)
		if err != nil {
			return nil, err
		}
		score.ID = msg.ID
		score.ChannelID = msg.ChannelID
		score.Username = msg.Author.Username
		return score, nil
	case discordgo.MessageTypeChatInputCommand:
		return nil, ErrNotScore
	default:
		return nil, fmt.Errorf("Unhandled message type = %d", msg.Type)
	}
}

func ParseScores(messages []*discordgo.Message) ([]Score, error) {
	scores := make([]Score, 0, len(messages))
	for _, msg := range messages {
		score, err := ParseScoreFromMessage(msg)
		if err != nil {
			if err != ErrNotScore {
				logPrintln("%v", err)
			}
			continue
		}
		scores = append(scores, *score)
	}
	return scores, nil
}
