package store

import "context"

var AssertStoreRecreatable = assertStoreRecreatable

type EnvironmentRow = environmentRow

var ErrUnitEnded = errUnitEnded
var ErrWaitedOnUnit = errWaitedOnUnit
var GrantRequest = grantRequest

type LeaseRow = leaseRow

var OpenLocation = openLocation
var OpenReadOnly = openReadOnly

type OrphanRow = orphanRow

var ReadOnly = readOnly
var RecordCallerProcess = recordCallerProcess
var Relocate = relocate

type Statement = statement

var Stmt = stmt
var StoreAddress = storeAddress
var StoreExists = storeExists
var StoreFiles = storeFiles

type TaskWithState = taskWithState

func NullableJSONText[T any](value *T) (*string, error) { return nullableJSONText(value) }

func QueryRow[T any](ctx context.Context, q queryer, query statement, scan rowReader[T]) (T, bool, error) {
	return queryRow(ctx, q, query, scan)
}

func ScanValue[T any](scan scanRow) (T, error) { return scanValue[T](scan) }

// DB is the store's connection, for tests of the package.
func (s *Store) DB() *connection { return s.db }

// SetOrchDir points the handle at another directory, for tests of the package.
func (h *Handle) SetOrchDir(dir string) { h.orchDir = dir }

// AfterUnit runs a hook after the current unit commits, for tests of the package.
func (s *Store) AfterUnit(ctx context.Context, run func(ctx context.Context) error) error {
	return s.afterUnit(ctx, run)
}
