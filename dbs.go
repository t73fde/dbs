//-----------------------------------------------------------------------------
// Copyright (c) 2025-present Detlef Stern
//
// This file is part of dbs.
//
// Tx is licensed under the latest version of the EUPL (European Union Public
// License). Please see file LICENSE.txt for your rights and obligations under
// this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2025-present Detlef Stern
//-----------------------------------------------------------------------------

// Package dbs provides some utility functions to work with databases.
package dbs

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

// ErrorLoggingScanRows produces a function that scans sql.Rows and logs
// if an error occurs.
func ErrorLoggingScanRows(logger *slog.Logger) ScanRowsFunc {
	return func(ctx context.Context, rows *sql.Rows, dest ...any) error {
		err := rows.Scan(dest...)
		if err != nil {
			logger.ErrorContext(ctx, "SQL", "error", err)
		}
		return err
	}
}

// ScanRowsFunc is a function that will scan sql.Rows.
type ScanRowsFunc func(context.Context, *sql.Rows, ...any) error

// ErrorLoggingScanRow produces a function that scans a sql.Row and logs
// if an error occurs.
func ErrorLoggingScanRow(logger *slog.Logger) func(context.Context, *sql.Row, ...any) error {
	return func(ctx context.Context, row *sql.Row, dest ...any) error {
		if row == nil {
			return ErrNoRow
		}
		err := row.Scan(dest...)
		if err != nil && err != sql.ErrNoRows {
			logger.ErrorContext(ctx, "SQL", "error", err)
		}
		return err
	}
}

// ErrNoRow signals a nil row object. Could be the result of a missing transaction.
var ErrNoRow = errors.New("no row to scan")

// ScanRowFunc is a function that will scan a sql.Row.
type ScanRowFunc func(context.Context, *sql.Row, ...any) error
