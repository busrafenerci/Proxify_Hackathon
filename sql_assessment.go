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

var sqlStages = [assessmentLength]int{basicQuestion, basicQuestion, intermediateQuestion, intermediateQuestion, intermediateQuestion, intermediateQuestion, advancedQuestion, advancedQuestion}

type sqlPlacementTask struct {
	Topic, Prompt string
	query         string
	seed          uint64
	ordered       bool
}

func sqlTask(index int, seed uint64) sqlPlacementTask {
	region := []string{"North", "South"}[seed%2]
	limit := 2 + seed%3
	minOrders := 2 + seed%2
	status := []string{"completed", "canceled"}[(seed>>2)%2]
	comparison := []string{"above", "below"}[(seed>>3)%2]
	operator := []string{">", "<"}[(seed>>3)%2]
	tasks := [assessmentLength]sqlPlacementTask{
		{Topic: "Filtering and projection", Prompt: fmt.Sprintf("List the id and total of every %s order, in that column order.", status),
			query: fmt.Sprintf(`SELECT id, total FROM orders WHERE status = '%s'`, status)},
		{Topic: "Sorting and limiting", Prompt: fmt.Sprintf("Return id and placed_on of the %d most recent completed orders. Sort newest date first and use the higher id first when dates match.", limit),
			query: fmt.Sprintf(`SELECT id, placed_on FROM orders WHERE status = 'completed' ORDER BY placed_on DESC, id DESC LIMIT %d`, limit), ordered: true},
		{Topic: "Joining tables", Prompt: fmt.Sprintf("List the order id and customer name for completed orders placed by customers in the %s region.", region),
			query: fmt.Sprintf(`SELECT o.id, c.name FROM orders o JOIN customers c ON c.id = o.customer_id WHERE c.region = '%s' AND o.status = 'completed'`, region)},
		{Topic: "Grouping and filtering groups", Prompt: fmt.Sprintf("For customers with at least %d completed orders, return customer id and number of completed orders. Exclude orders without a customer.", minOrders),
			query: fmt.Sprintf(`SELECT customer_id, COUNT(*) FROM orders WHERE status = 'completed' AND customer_id IS NOT NULL GROUP BY customer_id HAVING COUNT(*) >= %d`, minOrders)},
		{Topic: "Finding unmatched rows", Prompt: "Return the id and name of every customer who has never placed a completed order. Include customers with no orders, and customers with canceled orders only.",
			query: `SELECT c.id, c.name FROM customers c WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id AND o.status = 'completed')`},
		{Topic: "Comparing each row with its group", Prompt: fmt.Sprintf("Return order id and total for completed orders whose total is strictly %s that customer’s average completed-order total. Ignore NULL totals and orders without a customer.", comparison),
			query: fmt.Sprintf(`SELECT o.id, o.total FROM orders o WHERE o.status = 'completed' AND o.customer_id IS NOT NULL AND o.total %s (SELECT AVG(x.total) FROM orders x WHERE x.customer_id = o.customer_id AND x.status = 'completed')`, operator)},
		{Topic: "Ranking within groups", Prompt: "For each customer, return the completed orders with the two highest distinct non-NULL totals. Include every tie at either total. Return customer id, order id, and total. Exclude orders without a customer.",
			query: `WITH ranked AS (SELECT customer_id, id, total, DENSE_RANK() OVER (PARTITION BY customer_id ORDER BY total DESC) AS pos FROM orders WHERE status = 'completed' AND total IS NOT NULL AND customer_id IS NOT NULL) SELECT customer_id, id, total FROM ranked WHERE pos <= 2`},
		{Topic: "Comparing monthly activity", Prompt: "By customer and calendar month (YYYY-MM), count completed orders. Keep a month if its count exceeds that customer’s previous month with completed orders. Months without completed orders are skipped. Return customer id, month, count, and previous count. Exclude orders without a customer. Sort by customer id, then month, both ascending.",
			query: `WITH monthly AS (SELECT customer_id, substr(placed_on, 1, 7) AS month, COUNT(*) AS n FROM orders WHERE status = 'completed' AND customer_id IS NOT NULL GROUP BY customer_id, substr(placed_on, 1, 7)), trends AS (SELECT customer_id, month, n, LAG(n) OVER (PARTITION BY customer_id ORDER BY month) AS previous FROM monthly) SELECT customer_id, month, n, previous FROM trends WHERE n > previous ORDER BY customer_id, month`, ordered: true},
	}
	task := tasks[index]
	task.seed = seed
	return task
}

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
		{1, 90, 2, "completed"}, {1, 60, 2, "completed"}, {1, 10, 4, "completed"}, {2, 80, 3, "canceled"},
		{4, 20, 2, "completed"}, {4, 40, 4, "completed"}, {5, 35, 4, "completed"},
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
	expected, ok := sqlResult(conn, task.query, task.ordered)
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
