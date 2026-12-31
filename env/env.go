package env

var Env struct {
	Host string `env:"HOST" default:"127.0.0.1:8000"`

	StoragePath string `env:"STORAGE_PATH" default:"storage"`
	StorageType string `env:"STORAGE_TYPE" default:"local"`

	DBPath string `env:"DB_PATH" default:"./storage/db.sql"`
	DBType string `env:"DB_TYPE" default:"sqlite"`
}
