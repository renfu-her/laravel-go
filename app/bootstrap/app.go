package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	appmail "app/mail"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			m.Global.Append(web.MiddlewareFunc(jsonCharset))
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		// The framework ships log/resend/ses/failover mailers only;
		// register "smtp" so MAIL_MAILER=smtp with MAIL_HOST/PORT/
		// SCHEME/USERNAME/PASSWORD works (e.g. Mailtrap).
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", appmail.NewSMTP(app.Env()))
			return nil
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}

// jsonCharset declares UTF-8 on JSON responses so clients that don't assume
// RFC 8259's default (such as PowerShell 5.1's Invoke-WebRequest, which falls
// back to Latin-1) decode non-ASCII bodies correctly.
func jsonCharset(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Header.Get("Content-Type") == "application/json" {
		res.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	return res
}
