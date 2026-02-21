package main

import (
	"flag"
	"os"

	"orionx-marketdata/internal/bootstrap"
	"orionx-marketdata/internal/conf"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/joho/godotenv"
)

var (
	flagconf string
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func newApp(logger log.Logger) *kratos.App {
	// this would usually call bootstrap.wireApp
	return nil
}

func main() {
	flag.Parse()

	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
	)

	// Intentar cargar .env si existe, ignoramos el error si no está
	_ = godotenv.Load()

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
			env.NewSource(""), // Deja que Kratos mapee variables como ORIONX_PUSHER_KEY a orionx.pusher_key
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// Fallback manual para asegurar carga desde .env si el auto-mapping de Kratos falla
	if bc.Orionx.PusherKey == "" {
		bc.Orionx.PusherKey = os.Getenv("ORIONX__PUSHER_KEY")
	}
	if bc.Orionx.ApiKey == "" {
		bc.Orionx.ApiKey = os.Getenv("ORIONX__API_KEY")
	}
	if bc.Orionx.SecretKey == "" {
		bc.Orionx.SecretKey = os.Getenv("ORIONX__SECRET_KEY")
	}

	// Fallback para Base de Datos (Prioridad a variables de entorno)
	if os.Getenv("DATA__DATABASE__DRIVER") != "" {
		bc.Data.Database.Driver = os.Getenv("DATA__DATABASE__DRIVER")
	}
	if os.Getenv("DATA__DATABASE__SOURCE") != "" {
		bc.Data.Database.Source = os.Getenv("DATA__DATABASE__SOURCE")
	}

	if bc.Orionx.PusherKey == "" {
		panic("pusher_key is required (check .env or config.yaml)")
	}

	app, cleanup, err := bootstrap.WireApp(bc.Server, bc.Orionx, bc.Data, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
