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
	"fmt"
	"log/slog"
)

// ReadCoordinator allows to start either a read-only transaction.
type ReadCoordinator interface {
	// DoReadTx starts a read transaction.
	DoReadTx(context.Context, Func) error
}

// WriteCoordinator allows to start a read/write transaction.
type WriteCoordinator interface {
	// DoWriteTx starts a write transaction.
	DoWriteTx(context.Context, Func) error
}

// Coordinator allows to start either a read or a write transaction.
type Coordinator interface {
	ReadCoordinator
	WriteCoordinator
}

// Func is the actual transaction to be executed.
type Func func(context.Context) error

// NewCoordinator build a new default coordinator.
func NewCoordinator(db *sql.DB) Coordinator {
	return &defCoord{
		beginTx: db.BeginTx,
	}
}

type defCoord struct {
	beginTx func(context.Context, *sql.TxOptions) (*sql.Tx, error)
}

// DoReadTx executes a read-only transaction.
func (c *defCoord) DoReadTx(ctx context.Context, txf Func) error {
	return c.doTx(ctx, txf, &sql.TxOptions{
		Isolation: sql.LevelDefault,
		ReadOnly:  true,
	})
}

// DoWriteTx executes a transaction.
func (c *defCoord) DoWriteTx(ctx context.Context, txf Func) error {
	return c.doTx(ctx, txf, nil)
}

var errNoNestedTx = errors.New("nested transactions are not allowed")

func (c *defCoord) doTx(ctx context.Context, txf Func, opts *sql.TxOptions) error {
	if HasTx(ctx) {
		return errNoNestedTx
	}

	tx, err := c.beginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("unable to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err = txf(WithTx(ctx, tx)); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("unable to commit transaction: %w", err)
	}
	return nil
}

// LoggingCoordinator is a Coordinator that logs errors.
func LoggingCoordinator(coord Coordinator, logger *slog.Logger, level slog.Level) Coordinator {
	return &logCoord{coord: coord, logger: logger, level: level}
}

type logCoord struct {
	coord  Coordinator
	logger *slog.Logger
	level  slog.Level
}

// DoReadTx executes a read-only transaction.
func (c *logCoord) DoReadTx(ctx context.Context, txf Func) error {
	if err := c.coord.DoReadTx(ctx, txf); err != nil {
		c.logger.Log(ctx, c.level, "DoReadTx", "err", err)
		return err
	}
	return nil
}

// DoWriteTx executes a transaction.
func (c *logCoord) DoWriteTx(ctx context.Context, txf Func) error {
	if err := c.coord.DoWriteTx(ctx, txf); err != nil {
		c.logger.Log(ctx, c.level, "DoWriteTx", "err", err)
		return err
	}
	return nil
}

// ----- Context handling

// WithTx adds the given transaction to a new context.
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, ctxKey{}, tx)
}

// CurrentTx returns the currently active transaction, or nil.
func CurrentTx(ctx context.Context) *sql.Tx {
	if tx, ok := ctx.Value(ctxKey{}).(*sql.Tx); ok {
		return tx
	}
	return nil
}

// HasTx returns true, if a transaction is in progress.
func HasTx(ctx context.Context) bool { return CurrentTx(ctx) != nil }

// UseTx returns the current transaction, if possible. Otherwise an error
// is returned.
func UseTx(ctx context.Context) (*sql.Tx, error) {
	if tx := CurrentTx(ctx); tx != nil {
		return tx, nil
	}
	return nil, errNoTx
}

var errNoTx = errors.New("no transaction")

type ctxKey struct{}
