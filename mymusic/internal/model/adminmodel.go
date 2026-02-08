package model

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AdminModel = (*customAdminModel)(nil)

type (
	// AdminModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAdminModel.
	AdminModel interface {
		adminModel
		withSession(session sqlx.Session) AdminModel
		FindByUser(ctx context.Context, username string) (*Admin, error)
		FindByUsernameAndPwd(ctx context.Context, username string, password string) (*Admin, error)
		FindList(ctx context.Context, role string) ([]*Admin, error)
		UpdateUser(ctx context.Context, id uint64, username, password string) error
	}

	customAdminModel struct {
		*defaultAdminModel
	}
)

func (m *customAdminModel) FindByUsernameAndPwd(ctx context.Context, username string, password string) (*Admin, error) {
	query := fmt.Sprintf("select %s from %s where `user` = ? and `password`= ? limit 1", adminRows, m.table)
	var resp Admin
	err := m.conn.QueryRowCtx(ctx, &resp, query, username, password)
	switch {
	case err == nil:
		return &resp, nil
	case errors.Is(err, sqlx.ErrNotFound):
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
func (m *customAdminModel) FindByUser(ctx context.Context, username string) (*Admin, error) {
	//TODO implement me
	query := fmt.Sprintf("select %s from %s where `user` = ? limit 1", adminRows, m.table)
	var resp Admin
	err := m.conn.QueryRowCtx(ctx, &resp, query, username)
	switch {
	case err == nil:
		return &resp, nil
	case errors.Is(err, sqlx.ErrNotFound):
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customAdminModel) FindList(ctx context.Context, role string) ([]*Admin, error) {
	query := fmt.Sprintf("select %s from %s where `role` = ?", adminRows, m.table)
	var resp []*Admin
	err := m.conn.QueryRowsCtx(ctx, &resp, query, role)
	return resp, err
}

func (m *customAdminModel) UpdateUser(ctx context.Context, id uint64, username, password string) error {
	var query string
	var args []interface{}
	if password != "" {
		query = fmt.Sprintf("update %s set `user` = ?, `password` = ? where `id` = ?", m.table)
		args = []interface{}{username, password, id}
	} else {
		query = fmt.Sprintf("update %s set `user` = ? where `id` = ?", m.table)
		args = []interface{}{username, id}
	}
	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

// NewAdminModel returns a model for the database table.
func NewAdminModel(conn sqlx.SqlConn) AdminModel {
	return &customAdminModel{
		defaultAdminModel: newAdminModel(conn),
	}
}

func (m *customAdminModel) withSession(session sqlx.Session) AdminModel {
	return NewAdminModel(sqlx.NewSqlConnFromSession(session))
}
