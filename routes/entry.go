package routes

import (
	"krwasa/model"
	"net/http"
)

var page = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Krwasa Discord</title>
  </head>
  <body>
    <script>
    location.href = "https://01auth.undo.it/api/auth"
    </script>
  </body>
</html>
`

func Entry(ctx *model.Context) {
	token := ctx.Query("token")
	if token == "" {
		ctx.Text(page, 200)
		return
	}

	url := ctx.OAuthConfig.AuthCodeURL(token)
	ctx.Redirect(url, http.StatusSeeOther)
}
