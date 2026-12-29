package main

import (
	"log"
	"os"
	"reflect"

	"github.com/Ankumeah/tinyReg/app"
)

func LoadEnv() {
	log.Println("Loading env")

	t := reflect.TypeOf(app.App.Env)
	v := reflect.ValueOf(&app.App.Env).Elem()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		envName, ok := field.Tag.Lookup("env")
		if !ok {
			log.Fatalf("Error: env name for %s unset. Exiting\n", field.Name)
		}
		envValue, ok := os.LookupEnv(envName)
		envDefault, okDefault := field.Tag.Lookup("default")
		if !ok {
			if !okDefault {
				log.Fatalf("Error: env var %s unset. Exiting\n", envName)
			}
			envValue = envDefault
		}

		v.Field(i).SetString(envValue)
	}
}
