package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/builder"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/stringx"
)

var (
	commentFieldNames        = builder.RawFieldNames(&Comment{})
	commentRows              = strings.Join(commentFieldNames, ",")
	commentRowsExpectAutoSet = strings.Join(stringx.Remove(commentFieldNames, "`id`", "`created_at`", "`updated_at`"), ",")
)

type (
	commentModel interface {
		Insert(ctx context.Context, data *Comment) (sql.Result, error)
		FindByMusicID(ctx context.Context, musicID int64) ([]*Comment, error)
		Delete(ctx context.Context, id int64) error
	}

	defaultCommentModel struct {
		conn  sqlx.SqlConn
		table string
	}

	Comment struct {
		Id        int64     `db:"id"`
		MusicId   int64     `db:"music_id"`
		UserId    int64     `db:"user_id"`
		Content   string    `db:"content"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

func newCommentModel(conn sqlx.SqlConn) *defaultCommentModel {
	return &defaultCommentModel{
		conn:  conn,
		table: "`comment`",
	}
}

func (m *defaultCommentModel) Insert(ctx context.Context, data *Comment) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?)", m.table, commentRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.MusicId, data.UserId, data.Content)
	return ret, err
}

func (m *defaultCommentModel) FindByMusicID(ctx context.Context, musicID int64) ([]*Comment, error) {
	query := fmt.Sprintf("select %s from %s where `music_id` = ? order by `created_at` desc", commentRows, m.table)
	var resp []*Comment
	err := m.conn.QueryRowsCtx(ctx, &resp, query, musicID)
	return resp, err
}

func (m *defaultCommentModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func NewCommentModel(conn sqlx.SqlConn) commentModel {
	return newCommentModel(conn)
}
