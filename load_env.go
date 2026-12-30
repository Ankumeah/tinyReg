package main

import (
	"log"
	"os"
	"reflect"

	"github.com/Ankumeah/tinyReg/env"
)

func LoadEnv() {
	log.Println("Loading env")

	t := reflect.TypeOf(env.Env)
	v := reflect.ValueOf(&env.Env).Elem()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		envName, ok := field.Tag.Lookup("env")
		if !ok {
			log.Fatalf("Error: env name for %s unset. Exiting\n", field.Name)
		}
		envValue, ok := os.LookupEnv(envName)
		if !ok {
			envDefault, okDefault := field.Tag.Lookup("default")
			if !okDefault {
				log.Fatalf("Error: env var %s unset. Exiting\n", envName)
			}
			envValue = envDefault
		}

		v.Field(i).SetString(envValue)
	}
}
