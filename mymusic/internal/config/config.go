package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	MysqlConfig MysqlConfig `json:"mysqlConfig"`
	Auth        Auth
	RedisConfig redis.RedisConf
}
type Auth struct {
	Secret string `json:"secret"`
	Expire int64  `json:"expire"`
}
type MysqlConfig struct {
	Datasource string `json:"datasource"`
}
