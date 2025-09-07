package utils

import (
	"errors"
	"github.com/go-ini/ini"
)

type AppConfig struct {
	App App
	SSL SSL
	cfg *ini.File
}

var conf AppConfig

type App struct {
	Port string // do not strconv
	Addr string
	Base string
}
type SSL struct {
	Enabled bool
	CrtPath string
	KeyPath string
}

func (c *AppConfig) ReloadConfig() error {
	return c.cfg.Reload()

}
func GetConfig() (*AppConfig, error) {
	if conf.cfg == nil {
		return nil, errors.New("not init")
	}
	return &conf, nil
}
func InitAppConfig(filepath string) (*AppConfig, error) {
	f, err := ini.Load(filepath)
	if err != nil {
		return nil, err
	}
	conf := AppConfig{cfg: f}
	if err := f.MapTo(&conf); err != nil {
		return nil, err
	}
	return &conf, nil

}
