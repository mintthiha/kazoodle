// Package postgres keeps what has to outlive a room in a Postgres database. For
// now that is accounts and login sessions; rooms and games never come here.
//
// The tables are defined by the files in migrations/, which Open applies. The
// queries are written by hand in queries/, and sqlc turns each one into a typed
// Go function in package db (run `sqlc generate` in server/ after changing
// either). Nothing outside this package sees SQL or the generated types.
package postgres
