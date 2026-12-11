package main

import (
	"bufio"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/jackc/pgx/v5"
)

//go:embed entries.sql
var query string

func export(ctx context.Context, envFile string, limit any, dst io.Writer) (int, error) {
	excluded, err := excludedWords("excluded-words.json")
	if err != nil {
		return 0, err
	}
	conf, err := databaseConfig(envFile)
	if err != nil {
		return 0, err
	}
	conn, err := pgx.ConnectConfig(ctx, conf)
	if err != nil {
		return 0, errors.New("cannot connect to dictionary database; check network and credentials")
	}
	defer conn.Close(context.Background())
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	var hasRoots bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('public.word_roots') IS NOT NULL").Scan(&hasRoots); err != nil {
		return 0, err
	}
	sql := query
	if hasRoots {
		sql = strings.Replace(query, "/* word roots */ NULL::json", rootsSQL, 1)
	}
	rows, err := tx.Query(ctx, sql, limit, excluded)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	out := bufio.NewWriterSize(dst, 256*1024)
	n := 0
	for rows.Next() {
		var e entry
		if err = rows.Scan(&e.word, &e.phonetic, &e.translation, &e.tags, &e.roots); err != nil {
			return n, err
		}
		if strings.TrimSpace(e.word) != e.word || e.word == "" || e.word == "</>" || strings.ContainsAny(e.word, "\r\n") {
			return n, fmt.Errorf("unrepresentable headword %q", e.word)
		}
		if _, err = fmt.Fprintf(out, "%s\n%s\n</>\n", e.word, e.body()); err != nil {
			return n, err
		}
		n++
	}
	if err = rows.Err(); err != nil {
		return n, err
	}
	if err = out.Flush(); err != nil {
		return n, err
	}
	return n, tx.Commit(ctx)
}
