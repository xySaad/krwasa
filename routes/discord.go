package routes

import (
	"encoding/json"
	"krwasa/model"
	"net/http"

	"github.com/bwmarrin/discordgo"
)

type Info01 struct {
	Role     string
	Username string
}

func Discord(ctx *model.Context) {
	code := ctx.Query("code")
	state := ctx.Query("state")

	resp, err := http.Get("https://01auth.undo.it/api/auth/verify?token=" + state)
	if err != nil {
		ctx.Text(err.Error(), 500)
		return
	}
	if resp.StatusCode != http.StatusOK {
		resp.Write(ctx.Response)
		return
	}

	info01 := Info01{}
	err = json.NewDecoder(resp.Body).Decode(&info01)
	if err != nil {
		ctx.Text(err.Error(), 500)
		return
	}

	tokens, err := ctx.Exchange(code)
	if err != nil {
		ctx.Text("Exchange: "+err.Error(), 500)
		return
	}

	ts, err := discordgo.New("Bearer " + tokens.AccessToken)
	if err != nil {
		ctx.Text("New Client: "+err.Error(), 500)
		return
	}

	u, err := ts.User("@me")
	if err != nil {
		ctx.Text("@me: "+err.Error(), 500)
		return
	}

	role := findRole(ctx, info01.Role)
	if role == nil {
		return
	}
	err = ctx.Discord.GuildMemberAdd(ctx.GuildId, u.ID, &discordgo.GuildMemberAddParams{
		AccessToken: tokens.AccessToken,
		Nick:        info01.Username,
		Roles:       []string{*role},
	})
	if err != nil {
		ctx.Text("GuildMemberAdd: "+err.Error(), 500)
		return
	}

	ctx.Redirect("https://discord.com/channels/"+ctx.GuildId, http.StatusSeeOther)
}

func findRole(ctx *model.Context, role string) *string {
	roles, err := ctx.Discord.GuildRoles(ctx.GuildId)
	if err != nil {
		ctx.Text("Roles: "+err.Error(), 500)
		return nil
	}

	for _, r := range roles {
		if r.Name == "01-"+role {
			return &r.ID
		}
	}

	ctx.Text(role+"s are not allowed in this server", http.StatusForbidden)
	return nil
}
