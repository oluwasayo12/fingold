package providers

import (
	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/foundation"
)

type ViewServiceProvider struct {
}

func (provider *ViewServiceProvider) Register(app foundation.Application) {
	app.Singleton(binding.View, func(app foundation.Application) (any, error) {
		return &View{shared: make(map[string]any)}, nil
	})
}

func (provider *ViewServiceProvider) Boot(app foundation.Application) {
}

type View struct {
	shared map[string]any
}

func (v *View) Exists(view string) bool {
	return false
}

func (v *View) Share(key string, value any) {
	v.shared[key] = value
}

func (v *View) Shared(key string, def ...any) any {
	if val, ok := v.shared[key]; ok {
		return val
	}
	if len(def) > 0 {
		return def[0]
	}
	return nil
}

func (v *View) GetShared() map[string]any {
	return v.shared
}
