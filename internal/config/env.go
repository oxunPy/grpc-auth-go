package config

type Env int

const (
	Local Env = iota
	Dev
	Prod
)
