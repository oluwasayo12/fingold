package config

import (
	"fmt"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/contracts/cache"
	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/queue"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/gin"
	"github.com/goravel/postgres"
)

type ConfigServiceProvider struct {
}

func (provider *ConfigServiceProvider) Register(app foundation.Application) {
	fmt.Println("Config ServiceProvider Registering...")
	config := app.MakeConfig()

	config.Add("app", map[string]any{
		"name":               "FinGold",
		"env":                "local",
		"key":                config.Env("APP_KEY", "app_key"),
		"debug":              true,
		"url":                "http://localhost",
		"timezone":           "UTC",
		"bvn_encryption_key": config.Env("BVN_ENCRYPTION_KEY"),
	})

	config.Add("auth", map[string]any{
		"defaults": map[string]any{
			"guard": "api",
		},
		"guards": map[string]any{
			"api": map[string]any{
				"driver":   "jwt",
				"provider": "users",
			},
		},
		"providers": map[string]any{
			"users": map[string]any{
				"driver": "orm",
				"model":  &models.User{},
			},
		},
	})

	config.Add("jwt", map[string]any{
		"secret":      config.Env("JWT_SECRET", "secret"),
		"ttl":         60,
		"refresh_ttl": 20160,
	})

	config.Add("database", map[string]any{
		"default": config.Env("DB_CONNECTION", "postgres"),
		"connections": map[string]any{
			"postgres": map[string]any{
				"driver": "postgres",
				"via": func() (driver.Driver, error) {
					return postgres.NewPostgres(app.MakeConfig(), app.MakeLog(), nil, "postgres"), nil
				},
				"host":     config.Env("DB_HOST", "127.0.0.1"),
				"port":     config.Env("DB_PORT", "5432"),
				"database": config.Env("DB_DATABASE", "fingold"),
				"username": config.Env("DB_USERNAME", "fingold"),
				"password": config.Env("DB_PASSWORD", ""),
				"sslmode":  "disable",
			},
		},
		"migrations": map[string]any{
			"table": "migrations",
		},
	})
	fmt.Printf("Database Config: %+v\n", config.Get("database"))

	config.Add("redis", map[string]any{
		"default": "default",
		"connections": map[string]any{
			"default": map[string]any{
				"host":     config.Env("REDIS_HOST", "localhost"),
				"password": config.Env("REDIS_PASSWORD", ""),
				"port":     config.Env("REDIS_PORT", "6379"),
				"database": 0,
			},
		},
	})

	config.Add("queue", map[string]any{
		"default": "sync",
		"connections": map[string]any{
			"sync": map[string]any{
				"driver": "sync",
			},
			"redis": map[string]any{
				"driver": "redis",
				"via": func() (queue.Driver, error) {
					instance, err := app.MakeWith("goravel.redis.queue", map[string]any{"connection": "default"})
					if err != nil {
						return nil, err
					}
					return instance.(queue.Driver), nil
				},
				"connection":  "default",
				"queue":       "default",
				"retry_after": 90,
				"block_for":   5,
			},
		},
	})

	config.Add("cache", map[string]any{
		"default": "memory",
		"stores": map[string]any{
			"memory": map[string]any{
				"driver": "memory",
			},
			"redis": map[string]any{
				"driver": "redis",
				"via": func() (cache.Driver, error) {
					instance, err := app.MakeWith("goravel.redis.cache", map[string]any{"store": "redis"})
					if err != nil {
						return nil, err
					}
					return instance.(cache.Driver), nil
				},
				"connection": "default",
			},
		},
		"prefix": "fingold_cache",
	})
	config.Add("route", map[string]any{
		"default": "gin",
	})

	config.Add("http", map[string]any{
		"default": "gin",
		"host":    config.Env("APP_HOST", "0.0.0.0"),
		"port":    config.Env("APP_PORT", "3000"),
		"drivers": map[string]any{
			"gin": map[string]any{
				"route": func() (route.Route, error) {
					return gin.NewRoute(config, map[string]any{
						"driver": "gin",
					})
				},
				"debug": config.Env("APP_DEBUG", false),
			},
		},
	})
}

func (provider *ConfigServiceProvider) Boot(app foundation.Application) {
}
