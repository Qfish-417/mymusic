// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"mymusic/internal/config"
	"mymusic/internal/db"
	"mymusic/internal/model"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config     config.Config
	Mysql      sqlx.SqlConn
	Redis      *redis.Redis
	MusicModel model.MusicModel
	AdminModel model.AdminModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysql := db.NewMysql(c.MysqlConfig)
	redisConn := db.NewRedis(c.RedisConfig)
	return &ServiceContext{
		Config:     c,
		Mysql:      mysql,
		Redis:      redisConn,
		MusicModel: model.NewMusicModel(mysql),
		AdminModel: model.NewAdminModel(mysql),
	}
}
