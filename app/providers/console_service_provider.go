package providers

import (
	"fmt"

	"github.com/goravel/framework/contracts/foundation"
)

type ConsoleServiceProvider struct {
}

func (provider *ConsoleServiceProvider) Register(app foundation.Application) {
	fmt.Println("Cache Config in ConsoleProvider:", app.MakeConfig().GetString("cache.default"))
	// kernel := console.Kernel{}
	// facades.Schedule().Register(kernel.Schedule())
	// facades.Artisan().Register(kernel.Commands())
}

func (provider *ConsoleServiceProvider) Boot(app foundation.Application) {
}
