package app

var App = struct {
	Env struct {
		Host string `env:"HOST" default:"127.0.0.1:8000"`
	}
}{}
