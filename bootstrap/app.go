package bootstrap

import (
	"github.com/goravel/fingold/app/providers"
	"github.com/goravel/fingold/config"
	"github.com/goravel/framework/auth"
	"github.com/goravel/framework/cache"
	"github.com/goravel/framework/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database"
	impl "github.com/goravel/framework/foundation"
	"github.com/goravel/framework/hash"
	"github.com/goravel/framework/http"
	"github.com/goravel/framework/log"
	"github.com/goravel/framework/queue"
	"github.com/goravel/framework/route"
	"github.com/goravel/framework/schedule"
	"github.com/goravel/framework/validation"
	"github.com/goravel/gin"
	"github.com/goravel/postgres"
	"github.com/goravel/redis"
)

func Boot() {
	app := impl.NewApplication()
	
	// Configure app
	app = impl.NewApplicationBuilder(app).
		WithProviders(func() []foundation.ServiceProvider {
			return []foundation.ServiceProvider{
				&config.ConfigServiceProvider{},
				&log.ServiceProvider{},
				&database.ServiceProvider{},
				&cache.ServiceProvider{},
				&queue.ServiceProvider{},
				&route.ServiceProvider{},
				&schedule.ServiceProvider{},
				&console.ServiceProvider{},
				&auth.ServiceProvider{},
				&hash.ServiceProvider{},
				&validation.ServiceProvider{},
				&http.ServiceProvider{},
				&providers.ConsoleServiceProvider{},
				&providers.DatabaseServiceProvider{},
				&providers.ViewServiceProvider{},
				&gin.ServiceProvider{},
				&postgres.ServiceProvider{},
				&redis.ServiceProvider{},
			}
		}).Create()

	app.Boot()
}
