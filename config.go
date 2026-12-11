package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func databaseConfig(envFile string) (*pgx.ConnConfig, error) {
	optional := envFile == ""
	if optional {
		envFile = ".env"
	}

	cfg, err := godotenv.Read(envFile)
	if err != nil && !(optional && errors.Is(err, os.ErrNotExist)) {
		return nil, fmt.Errorf("cannot read env file %s", envFile)
	}
	get := func(key string) string {
		if s := os.Getenv(key); s != "" {
			return s
		}
		return cfg[key]
	}
	dsn := get("ODICT_MDX_DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("ODICT_MDX_DATABASE_URL is required")
	}
	conf, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid ODICT_MDX_DATABASE_URL")
	}
	if name := get("ODICT_MDX_DATABASE_NAME"); name != "" && name != conf.Database {
		return nil, errors.New("database name differs from ODICT_MDX_DATABASE_NAME")
	}
	return conf, nil
}
