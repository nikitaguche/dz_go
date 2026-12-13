package api

import "demo/app-3/config"

func Readfromconfig() *Config {
	res := config.GetKey()
	return res
}
