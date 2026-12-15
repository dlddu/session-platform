package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"hash"
	"io"
	"math"
	"os"
)

// The file digest identifies the standalone VACUUM INTO copy. The logical
// digest also works on the live slot, whose physical page layout can differ.
type workBookEvidence struct {
	FileSHA256   string `json:"file_sha256"`
	InputsSHA256 string `json:"inputs_sha256"`
}

func workBookCopyEvidence(ctx context.Context, path string) (workBookEvidence, error) {
	var evidence workBookEvidence
	copyDB, err := openWorkDBReadOnly(path)
	if err != nil {
		return evidence, err
	}
	defer copyDB.Close()
	tx, err := copyDB.BeginTx(ctx, nil)
	if err != nil {
		return evidence, err
	}
	defer tx.Rollback()
	evidence.InputsSHA256, err = workBookInputsDigest(ctx, tx)
	if err != nil {
		return evidence, err
	}
	file, err := os.Open(path)
	if err != nil {
		return evidence, err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return evidence, err
	}
	evidence.FileSHA256 = fmt.Sprintf("%x", sum.Sum(nil))
	return evidence, nil
}

// Certify one consistent live read against the actual copy. Apply repeats
// the comparison in the write transaction that does the carry and drop.
func workBookVerifyCopy(ctx context.Context, db *sql.DB, path string) (*workBookEvidence, error) {
	copy, err := workBookCopyEvidence(ctx, path)
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := workBookCheckLive(ctx, tx, copy.InputsSHA256); err != nil {
		return nil, err
	}
	return &copy, nil
}

func workBookCheckLive(ctx context.Context, tx *sql.Tx, authorized string) error {
	actual, err := workBookInputsDigest(ctx, tx)
	if err != nil {
		return err
	}
	if actual != authorized {
		return fmt.Errorf("%w: conversion inputs differ; take a new backup", errBookApplyDrifted)
	}
	return nil
}

// Include the entire target, the official records used by preflight/carry,
// the four relations whose existing contents affect carry, and the stored
// schema. Primary-key order makes this independent of VACUUM's row layout.
func workBookInputsDigest(ctx context.Context, tx *sql.Tx) (string, error) {
	sum := sha256.New()
	for _, query := range []string{
		"SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name",
		"SELECT * FROM sp_work_meta ORDER BY version",
		"SELECT * FROM sp_work_task_book ORDER BY task_id",
		"SELECT id,session_id,status,description FROM sp_work_tasks ORDER BY id",
		"SELECT id,task_id,ended_at,session_seq FROM sp_work_turns ORDER BY id",
		"SELECT turn_id,operation_target,dispatch_state,ticket FROM sp_work_turn_admin ORDER BY turn_id",
		"SELECT * FROM sp_work_review_subject ORDER BY task_id,seq",
		"SELECT * FROM sp_work_task_settlement ORDER BY task_id,seq",
		"SELECT * FROM sp_work_task_restriction ORDER BY task_id,seq",
		"SELECT * FROM sp_work_session_hold ORDER BY task_id,session_id",
		"SELECT * FROM sp_work_preserved_obligation ORDER BY task_id,seq",
		"SELECT * FROM sp_work_preserved_observation ORDER BY task_id,seq",
	} {
		if err := workBookHashQuery(ctx, tx, sum, query); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}

func workBookHashQuery(ctx context.Context, tx *sql.Tx, sum hash.Hash, query string) error {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	fmt.Fprintf(sum, "Q%q\n", query)
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		io.WriteString(sum, "R\n")
		for _, v := range values {
			// Length-prefix TEXT and BLOB so embedded NUL and arbitrary bytes
			// survive, and distinguish every SQLite storage class including NULL.
			switch v := v.(type) {
			case nil:
				io.WriteString(sum, "N\n")
			case int64:
				fmt.Fprintf(sum, "I%d\n", v)
			case float64:
				fmt.Fprintf(sum, "F%x\n", math.Float64bits(v))
			case string:
				fmt.Fprintf(sum, "T%d:", len(v))
				io.WriteString(sum, v)
			case []byte:
				fmt.Fprintf(sum, "B%d:", len(v))
				sum.Write(v)
			default:
				return fmt.Errorf("unexpected SQLite value type %T in conversion inputs", v)
			}
		}
	}
	return rows.Err()
}
