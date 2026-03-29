package model

import (
	config "krwasa/config/generated"

	"github.com/bwmarrin/discordgo"
	"github.com/xySaad/trail"
	"golang.org/x/oauth2"
)

type Context struct {
	trail.Context
	Discord     *discordgo.Session
	GuildId     string
	OAuthConfig oauth2.Config
}

func NewContext(discord *discordgo.Session) *Context {

	return &Context{
		Discord: discord,
		GuildId: config.GetDiscord().GuildId,

		OAuthConfig: oauth2.Config{
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
			ClientID:     config.GetDiscordClient().Id,
			ClientSecret: config.GetDiscordClient().Secret,
			Scopes:       []string{"identify", "guilds.join"},
			RedirectURL:  config.GetConfig().Domain + "/discord",
		},
	}
}

func (c *Context) Exchange(code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return c.OAuthConfig.Exchange(c.Request.Context(), code, opts...)
}
