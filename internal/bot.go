package internal

import (
	"errors"
	"os"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/gateway"
)

type Bot struct {
	Client *bot.Client
}

func New(listeners ...bot.EventListener) (*Bot, error) {
	allListeners := append([]bot.EventListener{}, listeners...)

	token := os.Getenv("disgo_token")
	if token == "" {
		return nil, errors.New("disgo_token must be declared to run it")
	}

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithIntents(
			gateway.IntentGuilds,
			gateway.IntentGuildMessages,
			gateway.IntentMessageContent,
		)),
		bot.WithCacheConfigOpts(cache.WithCaches(cache.FlagGuilds)),
		bot.WithEventListeners(allListeners...),
	)

	if err != nil {
		return nil, err
	}

	return &Bot{
		Client: client,
	}, nil
}
