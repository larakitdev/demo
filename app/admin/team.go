package admin

import (
	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
)

// Team lists who works in the panel. It only shows them: the demo can't add people or change passwords.
func Team() *larakit.Resource[models.User] {
	return larakit.For[models.User]("team", "Team").Icon("shield").Group("People").
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable().Description("email"),
			larakit.Badge("role", "Role").Labels(map[string]string{"admin": "Admin", "editor": "Editor", "support": "Support"}).
				Colors(map[string]string{"admin": "primary", "editor": "info", "support": "gray"}),
			larakit.Text("created_at", "Joined").Date().Sortable(),
		).
		DefaultSort("name")
}
