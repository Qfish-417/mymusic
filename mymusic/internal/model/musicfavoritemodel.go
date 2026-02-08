package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/builder"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/stringx"
)

var (
	musicFavoriteFieldNames          = builder.RawFieldNames(&MusicFavorite{})
	musicFavoriteRows                = strings.Join(musicFavoriteFieldNames, ",")
	musicFavoriteRowsExpectAutoSet   = strings.Join(stringx.Remove(musicFavoriteFieldNames, "`id`", "`created_at`"), ",")
)

type (
	musicFavoriteModel interface {
		Insert(ctx context.Context, data *MusicFavorite) (sql.Result, error)
		FindOne(ctx context.Context, musicID, userID int64) (*MusicFavorite, error)
		Delete(ctx context.Context, musicID, userID int64) error
		CheckExists(ctx context.Context, musicID, userID int64) (bool, error)
	}

	defaultMusicFavoriteModel struct {
		conn  sqlx.SqlConn
		table string
	}

	MusicFavorite struct {
		Id        int64     `db:"id"`
		MusicId   int64     `db:"music_id"`
		UserId    int64     `db:"user_id"`
		CreatedAt time.Time `db:"created_at"`
	}
)

func newMusicFavoriteModel(conn sqlx.SqlConn) *defaultMusicFavoriteModel {
	return &defaultMusicFavoriteModel{
		conn:  conn,
		table: "`music_favorite`",
	}
}

func (m *defaultMusicFavoriteModel) Insert(ctx context.Context, data *MusicFavorite) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?)", m.table, musicFavoriteRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.MusicId, data.UserId)
	return ret, err
}

func (m *defaultMusicFavoriteModel) FindOne(ctx context.Context, musicID, userID int64) (*MusicFavorite, error) {
	query := fmt.Sprintf("select %s from %s where `music_id` = ? and `user_id` = ? limit 1", musicFavoriteRows, m.table)
	var resp MusicFavorite
	err := m.conn.QueryRowCtx(ctx, &resp, query, musicID, userID)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultMusicFavoriteModel) Delete(ctx context.Context, musicID, userID int64) error {
	query := fmt.Sprintf("delete from %s where `music_id` = ? and `user_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, musicID, userID)
	return err
}

func (m *defaultMusicFavoriteModel) CheckExists(ctx context.Context, musicID, userID int64) (bool, error) {
	_, err := m.FindOne(ctx, musicID, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func NewMusicFavoriteModel(conn sqlx.SqlConn) musicFavoriteModel {
	return newMusicFavoriteModel(conn)
}
