//-----------------------------------------------------------------------------
// Copyright (c) 2025-present Detlef Stern
//
// This file is part of dbs.
//
// dbs is licensed under the latest version of the EUPL (European Union Public
// License). Please see file LICENSE.txt for your rights and obligations under
// this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2025-present Detlef Stern
//-----------------------------------------------------------------------------

// Package tx provides a simpler way to work with SQL transactions.
package tx

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

// Tx is the interface with allowed transaction operations.
type Tx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type outsideTx struct{}

// ErrNoTx signals a missing transaction.
var ErrNoTx = errors.New("no active transaction")

func (outsideTx) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, ErrNoTx
}
func (outsideTx) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	return nil, ErrNoTx
}
func (outsideTx) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, ErrNoTx
}
func (outsideTx) QueryRowContext(context.Context, string, ...any) *sql.Row {
	return nil
}

// DebugLoggingTx enriches a Tx object with debug logging its method calls.
func DebugLoggingTx(logger *slog.Logger) Enrich {
	return func(_ context.Context, tx Tx) Tx {
		return &debugLoggingTx{
			origTx: tx,
			logger: logger,
		}
	}
}

type debugLoggingTx struct {
	origTx Tx
	logger *slog.Logger
}

func (dltx *debugLoggingTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	dltx.logger.DebugContext(ctx, "SQL", "exec", query, "args", args)
	return dltx.origTx.ExecContext(ctx, query, args...)
}
func (dltx *debugLoggingTx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	dltx.logger.DebugContext(ctx, "SQL", "prepare", query)
	return dltx.origTx.PrepareContext(ctx, query)
}
func (dltx *debugLoggingTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	dltx.logger.DebugContext(ctx, "SQL", "query", query, "args", args)
	return dltx.origTx.QueryContext(ctx, query, args...)
}
func (dltx *debugLoggingTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	dltx.logger.DebugContext(ctx, "SQL", "queryrow", query, "args", args)
	return dltx.origTx.QueryRowContext(ctx, query, args...)
}

// ErrorLoggingTx enriches a Tx object with logging call errors.
func ErrorLoggingTx(logger *slog.Logger) Enrich {
	return func(_ context.Context, tx Tx) Tx {
		return &errorLoggingTx{
			origTx: tx,
			logger: logger,
		}
	}
}

type errorLoggingTx struct {
	origTx Tx
	logger *slog.Logger
}

func (eltx *errorLoggingTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	result, err := eltx.origTx.ExecContext(ctx, query, args...)
	if err != nil {
		eltx.logger.ErrorContext(ctx, "SQL", "error", err, "exec", query, "args", args)
	}
	return result, err
}
func (eltx *errorLoggingTx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	stmt, err := eltx.origTx.PrepareContext(ctx, query)
	if err != nil {
		eltx.logger.ErrorContext(ctx, "SQL", "error", err, "prepare", query)
	}
	return stmt, err
}
func (eltx *errorLoggingTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	rows, err := eltx.origTx.QueryContext(ctx, query, args...)
	if err != nil {
		eltx.logger.ErrorContext(ctx, "SQL", "error", err, "query", query, "args", args)
	}
	return rows, err
}
func (eltx *errorLoggingTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return eltx.origTx.QueryRowContext(ctx, query, args...)
}

// CollectEnricher applies all given enricher sequentially.
func CollectEnricher(es ...Enrich) Enrich {
	if len(es) == 0 {
		return nil
	}
	if len(es) == 1 {
		return es[0]
	}
	return func(ctx context.Context, tx Tx) Tx {
		for _, e := range es {
			if e != nil {
				tx = e(ctx, tx)
			}
		}
		return tx
	}
}
