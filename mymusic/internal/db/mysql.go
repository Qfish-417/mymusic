package db

import (
	"context"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"mymusic/internal/config"
)

func NewMysql(mysqlConfig config.MysqlConfig) sqlx.SqlConn {
	mysql := sqlx.NewMysql(mysqlConfig.Datasource)
	db, err := mysql.RawDB()
	if err != nil {
		panic(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err = db.PingContext(ctx)
	if err != nil {
		panic(err)
	}
	return mysql
}
