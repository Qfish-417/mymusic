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
	musicFieldNames          = builder.RawFieldNames(&Music{})
	musicRows                = strings.Join(musicFieldNames, ",")
	musicRowsExpectAutoSet   = strings.Join(stringx.Remove(musicFieldNames, "`id`", "`created_at`", "`updated_at`"), ",")
	musicRowsWithPlaceHolder = strings.Join(stringx.Remove(musicFieldNames, "`id`", "`created_at`", "`updated_at`"), "=?,") + "=?"
)

type (
	MusicModel interface {
		Insert(ctx context.Context, data *Music) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*Music, error)
		FindList(ctx context.Context, page, pageSize int, category, keyword string) ([]*Music, int64, error)
		FindAllCategories(ctx context.Context) ([]string, error)
		Update(ctx context.Context, data *Music) error
		Delete(ctx context.Context, id int64) error
		IncrementPlayCount(ctx context.Context, id int64) error
		IncrementLikeCount(ctx context.Context, id int64, delta int) error
		IncrementFavoriteCount(ctx context.Context, id int64, delta int) error
		FindFavoritesByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*Music, int64, error)
	}

	defaultMusicModel struct {
		conn  sqlx.SqlConn
		table string
	}

	Music struct {
		Id            int64     `db:"id"`
		Title         string    `db:"title"`
		Artist        string    `db:"artist"`
		Album         string    `db:"album"`
		Category      string    `db:"category"`
		FilePath      string    `db:"file_path"`
		CoverPath     string    `db:"cover_path"`
		Lyrics        string    `db:"lyrics"`
		Duration      int       `db:"duration"`
		PlayCount     int       `db:"play_count"`
		LikeCount     int       `db:"like_count"`
		FavoriteCount int       `db:"favorite_count"`
		UploadUserId  int64     `db:"upload_user_id"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

func newMusicModel(conn sqlx.SqlConn) *defaultMusicModel {
	return &defaultMusicModel{
		conn:  conn,
		table: "`music`",
	}
}

func (m *defaultMusicModel) Insert(ctx context.Context, data *Music) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, musicRowsExpectAutoSet)
	return m.conn.ExecCtx(ctx, query, data.Title, data.Artist, data.Album, data.Category, data.FilePath, data.CoverPath, data.Lyrics, data.Duration, data.PlayCount, data.LikeCount, data.FavoriteCount, data.UploadUserId)
}

func (m *defaultMusicModel) FindOne(ctx context.Context, id int64) (*Music, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", musicRows, m.table)
	var resp Music
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultMusicModel) FindList(ctx context.Context, page, pageSize int, category, keyword string) ([]*Music, int64, error) {
	offset := (page - 1) * pageSize

	var whereClauses []string
	var queryArgs []interface{}
	var countArgs []interface{}

	if category != "" {
		whereClauses = append(whereClauses, "`category` = ?")
		queryArgs = append(queryArgs, category)
		countArgs = append(countArgs, category)
	}

	if keyword != "" {
		whereClauses = append(whereClauses, "(`title` LIKE ? OR `artist` LIKE ?)")
		like := "%" + keyword + "%"
		queryArgs = append(queryArgs, like, like)
		countArgs = append(countArgs, like, like)
	}

	whereStmt := ""
	if len(whereClauses) > 0 {
		whereStmt = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf("SELECT %s FROM %s%s ORDER BY `like_count` DESC, `created_at` DESC LIMIT ? OFFSET ?", musicRows, m.table, whereStmt)
	queryArgs = append(queryArgs, pageSize, offset)

	var resp []*Music
	err := m.conn.QueryRowsCtx(ctx, &resp, query, queryArgs...)
	if err != nil {
		if err == sql.ErrNoRows || err == sqlx.ErrNotFound {
			return []*Music{}, 0, nil
		}
		return nil, 0, err
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", m.table, whereStmt)
	var total int64
	err = m.conn.QueryRowCtx(ctx, &total, countQuery, countArgs...)
	if err != nil {
		return nil, 0, err
	}

	return resp, total, nil
}

func (m *defaultMusicModel) Update(ctx context.Context, data *Music) error {
	query := fmt.Sprintf("update %s set %s where `id` = ?", m.table, musicRowsWithPlaceHolder)
	_, err := m.conn.ExecCtx(ctx, query, data.Title, data.Artist, data.Album, data.Category, data.FilePath, data.CoverPath, data.Lyrics, data.Duration, data.PlayCount, data.LikeCount, data.FavoriteCount, data.UploadUserId, data.Id)
	return err
}

func (m *defaultMusicModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *defaultMusicModel) IncrementPlayCount(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `play_count` = `play_count` + 1 where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *defaultMusicModel) IncrementLikeCount(ctx context.Context, id int64, delta int) error {
	query := fmt.Sprintf("update %s set `like_count` = `like_count` + ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, delta, id)
	return err
}

func (m *defaultMusicModel) IncrementFavoriteCount(ctx context.Context, id int64, delta int) error {
	query := fmt.Sprintf("update %s set `favorite_count` = `favorite_count` + ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, delta, id)
	return err
}

func (m *defaultMusicModel) FindFavoritesByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*Music, int64, error) {
	offset := (page - 1) * pageSize
	fields := strings.Split(musicRows, ",")
	prefixedFields := make([]string, len(fields))
	for i, field := range fields {
		prefixedFields[i] = "m." + strings.TrimSpace(field)
	}
	query := fmt.Sprintf(`
		SELECT %s FROM %s m
		INNER JOIN music_favorite mf ON m.id = mf.music_id
		WHERE mf.user_id = ?
		ORDER BY mf.created_at DESC
		LIMIT ? OFFSET ?
	`, strings.Join(prefixedFields, ","), m.table)

	var resp []*Music
	err := m.conn.QueryRowsCtx(ctx, &resp, query, userID, pageSize, offset)
	if err != nil {
		if err == sql.ErrNoRows || err == sqlx.ErrNotFound {
			return []*Music{}, 0, nil
		}
		return nil, 0, err
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM music_favorite WHERE user_id = ?")
	var total int64
	err = m.conn.QueryRowCtx(ctx, &total, countQuery, userID)
	if err != nil {
		return nil, 0, err
	}

	return resp, total, nil
}

func (m *defaultMusicModel) FindAllCategories(ctx context.Context) ([]string, error) {
	query := fmt.Sprintf("SELECT DISTINCT `category` FROM %s WHERE `category` != '' ORDER BY `category` ASC", m.table)
	var categories []string
	err := m.conn.QueryRowsCtx(ctx, &categories, query)
	if err != nil {
		return nil, err
	}
	return categories, nil
}

func NewMusicModel(conn sqlx.SqlConn) MusicModel {
	return newMusicModel(conn)
}
