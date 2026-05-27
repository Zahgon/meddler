package meddler

import (
	"database/sql"
)

type dbErr struct {
	msg string
	err error
}

func (err *dbErr) Error() string { _ = "STUB: not implemented"; return "" }

// DriverErr returns the original error as returned by the database driver
// if the error comes from the driver, with the second value set to true.
// Otherwise, it returns err itself with false as second value.
func DriverErr(err error) (error, bool) { _ = "STUB: not implemented"; return nil, false }

// DB is a generic database interface, matching both *sql.Db and *sql.Tx
type DB interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

// Load loads a record using a query for the primary key field.
// Returns sql.ErrNoRows if not found.
func (d *Database) Load(db DB, table string, dst interface{}, pk int64) error {
	_ = "STUB: not implemented"
	return nil
}

// make sure we have a primary key field

// run the query

// scan the row

// Load using the Default Database type
func Load(db DB, table string, dst interface{}, pk int64) error {
	_ = "STUB: not implemented"
	return nil
}

// Insert performs an INSERT query for the given record.
// If the record has a primary key flagged, it must be zero, and it
// will be set to the newly-allocated primary key value from the database
// as returned by LastInsertId.
func (d *Database) Insert(db DB, table string, src interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// gather the query parts

// run the query

// save the new primary key

// no primary key, so no need to lookup new value

// Insert using the Default Database type
func Insert(db DB, table string, src interface{}) error { _ = "STUB: not implemented"; return nil }

// Update performs and UPDATE query for the given record.
// The record must have an integer primary key field that is non-zero,
// and it will be used to select the database row that gets updated.
func (d *Database) Update(db DB, table string, src interface{}) error {
	_ = "STUB: not implemented"
	// gather the query parts
	return nil
}

// form the column=placeholder pairs

// run the query

// Update using the Default Database type
func Update(db DB, table string, src interface{}) error { _ = "STUB: not implemented"; return nil }

// Save performs an INSERT or an UPDATE, depending on whether or not
// a primary keys exists and is non-zero.
func (d *Database) Save(db DB, table string, src interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Save using the Default Database type
func Save(db DB, table string, src interface{}) error { _ = "STUB: not implemented"; return nil }

// QueryRow performs the given query with the given arguments, scanning a
// single row of results into dst. Returns sql.ErrNoRows if there was no
// result row.
func (d *Database) QueryRow(db DB, dst interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	// perform the query
	return nil
}

// gather the result

// QueryRow using the Default Database type
func QueryRow(db DB, dst interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// QueryAll performs the given query with the given arguments, scanning
// all results rows into dst.
func (d *Database) QueryAll(db DB, dst interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	// perform the query
	return nil
}

// gather the results

// QueryAll using the Default Database type
func QueryAll(db DB, dst interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
