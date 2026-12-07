package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/embed"
)

const sqlAnswerLimit = 2000

func setupSQLFixture(conn *sqlite3.Conn, seed uint64) error {
	random := rand.New(rand.NewPCG(seed, seed^0xe8d627a1))
	ids := random.Perm(6)
	base := 100 + random.IntN(700)
	for i := range ids {
		ids[i] += base
	}
	var setup strings.Builder
	setup.WriteString(`CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, region TEXT NOT NULL);
CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, status TEXT NOT NULL, total INTEGER, placed_on TEXT NOT NULL);`)
	for i, name := range []string{"Ada", "Deniz", "Esra", "Mert", "Rana", "Selin"} {
		fmt.Fprintf(&setup, "INSERT INTO customers VALUES (%d,'%s','%s');", ids[i], name, []string{"North", "South"}[i%2])
	}
	type fixtureOrder struct {
		customer, total, month int
		status                 string
	}
	orders := []fixtureOrder{
		{0, 20, 1, "completed"}, {0, 50, 3, "completed"}, {0, 50, 3, "completed"}, {0, 70, 3, "completed"},
		{0, 95, 4, "canceled"}, {0, -1, 4, "completed"}, {1, 25, 1, "completed"}, {1, 25, 2, "completed"},
		{1, 90, 2, "completed"}, {1, 90, 2, "completed"}, {1, 60, 2, "completed"}, {1, 10, 4, "completed"}, {2, 80, 3, "canceled"}, {2, -1, 5, "canceled"},
		{4, 20, 2, "completed"}, {4, 40, 4, "completed"}, {5, 35, 2, "completed"}, {5, -1, 2, "completed"}, {5, 50, 4, "completed"},
		{-1, 12, 4, "completed"}, {-1, -1, 1, "completed"},
	}
	orderBase := 1000 + random.IntN(2000)
	for i, index := range random.Perm(len(orders)) {
		order := orders[index]
		customer, total := "NULL", "NULL"
		if order.customer >= 0 {
			customer = strconv.Itoa(ids[order.customer])
		}
		if order.total >= 0 {
			total = strconv.Itoa(order.total + base)
		}
		fmt.Fprintf(&setup, "INSERT INTO orders VALUES (%d,%s,'%s',%s,'2025-%02d-10');", orderBase+i, customer, order.status, total, order.month)
	}
	return conn.Exec(setup.String())
}

func authorizeSQLAssessment(action sqlite3.AuthorizerActionCode, table, function, schema, _ string) sqlite3.AuthorizerReturnCode {
	switch action {
	case sqlite3.AUTH_SELECT:
		return sqlite3.AUTH_OK
	case sqlite3.AUTH_READ:
		if (schema == "main" || schema == "") && (table == "orders" || table == "customers") {
			return sqlite3.AUTH_OK
		}
	case sqlite3.AUTH_FUNCTION:
		switch strings.ToLower(function) {
		case "abs", "avg", "coalesce", "count", "date", "dense_rank", "first_value", "glob", "ifnull", "iif", "lag", "last_value", "lead", "length", "like", "lower", "ltrim", "max", "min", "nullif", "rank", "round", "row_number", "rtrim", "strftime", "substr", "substring", "sum", "total", "trim", "upper":
			return sqlite3.AUTH_OK
		}
	}
	return sqlite3.AUTH_DENY
}

func (task sqlPlacementTask) grade(ctx context.Context, answer string) bool {
	answer = strings.TrimSpace(answer)
	if answer == "" || len([]rune(answer)) > sqlAnswerLimit || strings.ContainsRune(answer, 0) {
		return false
	}
	for offset := uint64(0); offset < 3; offset++ {
		if !task.matchesFixture(ctx, answer, task.seed+offset*17) {
			return false
		}
	}
	return true
}

func (task sqlPlacementTask) matchesFixture(ctx context.Context, answer string, seed uint64) bool {
	conn, err := sqlite3.Open(":memory:")
	if err != nil {
		return false
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	conn.SetInterrupt(ctx)
	if err := setupSQLFixture(conn, seed); err != nil {
		return false
	}
	conn.Limit(sqlite3.LIMIT_LENGTH, 16384)
	conn.Limit(sqlite3.LIMIT_EXPR_DEPTH, 50)
	if err := conn.SetAuthorizer(authorizeSQLAssessment); err != nil {
		return false
	}
	expected, ok := sqlResult(conn, task.query(task.choices[0]), task.ordered)
	if !ok {
		return false
	}
	actual, ok := sqlResult(conn, answer, task.ordered)
	return ok && actual.columns == expected.columns && slices.Equal(actual.rows, expected.rows)
}

type sqlResultSet struct {
	columns int
	rows    []string
}

func sqlResult(conn *sqlite3.Conn, query string, ordered bool) (sqlResultSet, bool) {
	statement, tail, err := conn.Prepare(query)
	if err != nil || statement == nil {
		return sqlResultSet{}, false
	}
	defer statement.Close()
	count := statement.ColumnCount()
	if !statement.ReadOnly() || statement.BindCount() != 0 || count < 1 || count > 4 {
		return sqlResultSet{}, false
	}
	if strings.TrimSpace(tail) != "" {
		next, _, err := conn.Prepare(tail)
		if next != nil {
			next.Close()
		}
		if next != nil || err != nil {
			return sqlResultSet{}, false
		}
	}
	result := sqlResultSet{columns: count}
	for statement.Step() {
		if len(result.rows) >= 64 {
			return sqlResultSet{}, false
		}
		row := make([]any, count)
		for column := range row {
			switch statement.ColumnType(column) {
			case sqlite3.INTEGER, sqlite3.FLOAT:
				row[column] = statement.ColumnFloat(column)
			case sqlite3.TEXT:
				row[column] = statement.ColumnText(column)
			case sqlite3.NULL:
				row[column] = nil
			default:
				return sqlResultSet{}, false
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return sqlResultSet{}, false
		}
		result.rows = append(result.rows, string(encoded))
	}
	if !ordered {
		slices.Sort(result.rows)
	}
	return result, statement.Err() == nil
}
