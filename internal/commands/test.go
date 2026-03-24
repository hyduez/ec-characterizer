package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

var test = discord.SlashCommandCreate{
	Name:        "test",
	Description: "test command",
}

func TestHandler(e *handler.CommandEvent) error {
	return e.CreateMessage(discord.MessageCreate{Content: "test passed"})
}
