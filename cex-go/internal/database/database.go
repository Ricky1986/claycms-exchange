// Package database 负责打开 MySQL 连接、创建数据库并执行 schema 迁移。
package database

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"cex-go/config"
)

//go:embed schema.sql
var schemaSQL string

// Open 连接 MySQL，创建数据库（若不存在），执行建表迁移后返回连接池。
func Open(cfg *config.Config) (*sql.DB, error) {
	// 先不带库名连接，创建数据库。
	bootstrap, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open bootstrap connection: %w", err)
	}
	defer bootstrap.Close()

	if _, err := bootstrap.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.DBName,
	)); err != nil {
		return nil, fmt.Errorf("create database: %w", err)
	}

	db, err := sql.Open("mysql", cfg.DSNWithDB())
	if err != nil {
		return nil, fmt.Errorf("open db connection: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

// migrate 按分号拆分 schema.sql 逐条执行（均为 IF NOT EXISTS，可重复执行）。
func migrate(db *sql.DB) error {
	for _, stmt := range strings.Split(schemaSQL, ";") {
		s := strings.TrimSpace(stmt)
		if s == "" {
			continue
		}
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("exec schema: %w\nstatement: %s", err, s)
		}
	}
	return nil
}
