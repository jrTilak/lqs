// Package env loads and validates application settings at startup.
package env

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/joho/godotenv"
)

var Config EnvFlags

// Load reads .env if present, keeping variables already set in the environment.
func Load() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("could not load .env: check file permissions and use KEY=value for each setting")
	}

	validate := validator.New()
	if err := validate.RegisterValidation("notblank", validators.NotBlank); err != nil {
		return err
	}
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		return field.Tag.Get("env")
	})

	var cfg EnvFlags
	parseErr := env.Parse(&cfg)
	// Report all invalid keys together without printing their values.
	if err := validate.Struct(cfg); err != nil {
		var keys []string
		for _, field := range err.(validator.ValidationErrors) {
			keys = append(keys, field.Field())
		}
		return fmt.Errorf("missing or invalid environment variables: %s", strings.Join(keys, ", "))
	}
	if parseErr != nil {
		return errors.New("could not parse environment variables: check the value formats in .env.example")
	}

	Config = cfg
	return nil
}
