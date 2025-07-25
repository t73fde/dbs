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
func NewCoordinator(db *sql.DB, enrich Enrich) (Coordinator, Retrieve) {
	txRetrieve := func(ctx context.Context) Tx {
		if tx := currentTx(ctx); tx != nil {
			return tx
		}
		return outsideTx{}
	}
	if enrich == nil {
		enrich = noEnrich
	}
	return &defCoord{
		beginTx: db.BeginTx,
		enrich:  enrich,
	}, txRetrieve
}

// Enrich a Tx object.
type Enrich func(context.Context, Tx) Tx

func noEnrich(_ context.Context, tx Tx) Tx { return tx }

// Retrieve is a function to retrieve a Tx from the given context.
type Retrieve func(ctx context.Context) Tx

type defCoord struct {
	beginTx func(context.Context, *sql.TxOptions) (*sql.Tx, error)
	enrich  Enrich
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
	if currentTx(ctx) != nil {
		return errNoNestedTx
	}

	tx, err := c.beginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("unable to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err = txf(withTx(ctx, c.enrich(ctx, tx))); err != nil {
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
		if err != sql.ErrNoRows {
			c.logger.Log(ctx, c.level, "DoReadTx", "err", err)
		}
		return err
	}
	return nil
}

// DoWriteTx executes a transaction.
func (c *logCoord) DoWriteTx(ctx context.Context, txf Func) error {
	if err := c.coord.DoWriteTx(ctx, txf); err != nil {
		if err != sql.ErrNoRows {
			c.logger.Log(ctx, c.level, "DoWriteTx", "err", err)
		}
		return err
	}
	return nil
}

// ----- Context handling

// withTx adds the given transaction to a new context.
func withTx(ctx context.Context, tx Tx) context.Context {
	return context.WithValue(ctx, ctxKey{}, tx)
}

// currentTx returns the currently active transaction, or nil.
func currentTx(ctx context.Context) Tx {
	if tx, ok := ctx.Value(ctxKey{}).(Tx); ok {
		return tx
	}
	return nil
}

type ctxKey struct{}
