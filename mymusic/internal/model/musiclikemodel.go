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
	musicLikeFieldNames          = builder.RawFieldNames(&MusicLike{})
	musicLikeRows                = strings.Join(musicLikeFieldNames, ",")
	musicLikeRowsExpectAutoSet   = strings.Join(stringx.Remove(musicLikeFieldNames, "`id`", "`created_at`"), ",")
)

type (
	musicLikeModel interface {
		Insert(ctx context.Context, data *MusicLike) (sql.Result, error)
		FindOne(ctx context.Context, musicID, userID int64) (*MusicLike, error)
		Delete(ctx context.Context, musicID, userID int64) error
		CheckExists(ctx context.Context, musicID, userID int64) (bool, error)
	}

	defaultMusicLikeModel struct {
		conn  sqlx.SqlConn
		table string
	}

	MusicLike struct {
		Id        int64     `db:"id"`
		MusicId   int64     `db:"music_id"`
		UserId    int64     `db:"user_id"`
		CreatedAt time.Time `db:"created_at"`
	}
)

func newMusicLikeModel(conn sqlx.SqlConn) *defaultMusicLikeModel {
	return &defaultMusicLikeModel{
		conn:  conn,
		table: "`music_like`",
	}
}

func (m *defaultMusicLikeModel) Insert(ctx context.Context, data *MusicLike) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?)", m.table, musicLikeRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.MusicId, data.UserId)
	return ret, err
}

func (m *defaultMusicLikeModel) FindOne(ctx context.Context, musicID, userID int64) (*MusicLike, error) {
	query := fmt.Sprintf("select %s from %s where `music_id` = ? and `user_id` = ? limit 1", musicLikeRows, m.table)
	var resp MusicLike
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

func (m *defaultMusicLikeModel) Delete(ctx context.Context, musicID, userID int64) error {
	query := fmt.Sprintf("delete from %s where `music_id` = ? and `user_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, musicID, userID)
	return err
}

func (m *defaultMusicLikeModel) CheckExists(ctx context.Context, musicID, userID int64) (bool, error) {
	_, err := m.FindOne(ctx, musicID, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func NewMusicLikeModel(conn sqlx.SqlConn) musicLikeModel {
	return newMusicLikeModel(conn)
}
