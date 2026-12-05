package admin

import (
	"context"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
)

// Team lists who works in the panel. Its form only gives roles: the demo can't add people, rename them or
// change a password. Nobody can change their own roles there.
func Team() *larakit.Resource[models.User] {
	return larakit.For[models.User]("team", "Team").Icon("shield").Group("People").
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable().Description("email"),
			larakit.Text("created_at", "Joined").Date().Sortable(),
		).
		Form(func(models.TeamInput, *models.User) {},
			larakit.TextInput("name", "Name").Disabled(),
			larakit.TextInput("email", "Email").Disabled(),
			larakit.RolesField("Roles"),
		).
		AllowCreate(func(context.Context) bool { return false }).
		DefaultSort("name")
}
