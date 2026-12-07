package main

import (
	"fmt"
	"strings"
)

type sqlPlacementTask struct {
	Prompt       string
	query        string
	alternatives [3]string
	seed         uint64
	ordered      bool
}

func sqlTask(index int, seed uint64) sqlPlacementTask {
	region := []string{"North", "South"}[seed%2]
	limit := 2 + seed%3
	minOrders := 2 + seed%2
	status := []string{"completed", "canceled"}[(seed>>2)%2]
	comparison := []string{"above", "below"}[(seed>>3)%2]
	operator := []string{">", "<"}[(seed>>3)%2]
	tasks := [assessmentLength]sqlPlacementTask{
		{Prompt: fmt.Sprintf("List the id and total of every %s order, in that column order.", status),
			query: fmt.Sprintf(`SELECT id, total FROM orders WHERE status = '%s'`, status)},
		{Prompt: fmt.Sprintf("Return id and placed_on of the %d most recent completed orders. Sort newest date first and use the higher id first when dates match.", limit),
			query: fmt.Sprintf(`SELECT id, placed_on FROM orders WHERE status = 'completed' ORDER BY placed_on DESC, id DESC LIMIT %d`, limit), ordered: true},
		{Prompt: fmt.Sprintf("List the order id and customer name for completed orders placed by customers in the %s region.", region),
			query: fmt.Sprintf(`SELECT o.id, c.name FROM orders o JOIN customers c ON c.id = o.customer_id WHERE c.region = '%s' AND o.status = 'completed'`, region)},
		{Prompt: fmt.Sprintf("For customers with at least %d completed orders, return customer id and number of completed orders. Exclude orders without a customer.", minOrders),
			query: fmt.Sprintf(`SELECT customer_id, COUNT(*) FROM orders WHERE status = 'completed' AND customer_id IS NOT NULL GROUP BY customer_id HAVING COUNT(*) >= %d`, minOrders)},
		{Prompt: "Return the id and name of every customer who has never placed a completed order. Include customers with no orders, and customers with canceled orders only.",
			query: `SELECT c.id, c.name FROM customers c WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id AND o.status = 'completed')`},
		{Prompt: fmt.Sprintf("Return order id and total for completed orders whose total is strictly %s that customer’s average completed-order total. Ignore NULL totals and orders without a customer.", comparison),
			query: fmt.Sprintf(`SELECT o.id, o.total FROM orders o WHERE o.status = 'completed' AND o.customer_id IS NOT NULL AND o.total %s (SELECT AVG(x.total) FROM orders x WHERE x.customer_id = o.customer_id AND x.status = 'completed')`, operator)},
		{Prompt: "For each customer, return the completed orders with the two highest distinct non-NULL totals. Include every tie at either total. Return customer id, order id, and total. Exclude orders without a customer.",
			query: `WITH ranked AS (SELECT customer_id, id, total, DENSE_RANK() OVER (PARTITION BY customer_id ORDER BY total DESC) AS pos FROM orders WHERE status = 'completed' AND total IS NOT NULL AND customer_id IS NOT NULL) SELECT customer_id, id, total FROM ranked WHERE pos <= 2`},
		{Prompt: "By customer and calendar month (YYYY-MM), count completed orders. Keep a month if its count exceeds that customer’s previous month with completed orders. Months without completed orders are skipped. Return customer id, month, count, and previous count. Exclude orders without a customer. Sort by customer id, then month, both ascending.",
			query: `WITH monthly AS (SELECT customer_id, substr(placed_on, 1, 7) AS month, COUNT(*) AS n FROM orders WHERE status = 'completed' AND customer_id IS NOT NULL GROUP BY customer_id, substr(placed_on, 1, 7)), trends AS (SELECT customer_id, month, n, LAG(n) OVER (PARTITION BY customer_id ORDER BY month) AS previous FROM monthly) SELECT customer_id, month, n, previous FROM trends WHERE n > previous ORDER BY customer_id, month`, ordered: true},
	}
	task := tasks[index]
	task.seed = seed
	query := task.query
	switch index {
	case 0:
		task.alternatives = [3]string{
			strings.Replace(query, "status =", "status <>", 1), query + " AND total IS NOT NULL AND customer_id IS NOT NULL",
			strings.Replace(query, "id, total", "customer_id, total", 1),
		}
	case 1:
		task.alternatives = [3]string{
			strings.Replace(query, "id DESC", "id ASC", 1), strings.Replace(query, "placed_on DESC", "placed_on ASC", 1),
			strings.Replace(query, "WHERE status = 'completed' ", "", 1),
		}
	case 2:
		task.alternatives = [3]string{
			strings.Replace(query, "c.region =", "c.region <>", 1), strings.Replace(query, "o.status = 'completed'", "o.status = 'canceled'", 1),
			strings.Replace(query, "ON c.id = o.customer_id", "ON c.id = o.id", 1),
		}
	case 3:
		task.alternatives = [3]string{
			strings.Replace(query, "COUNT(*) >=", "COUNT(*) >", 1), strings.Replace(query, "status = 'completed' AND ", "", 1),
			strings.ReplaceAll(query, "COUNT(*)", "COUNT(total)"),
		}
	case 4:
		task.alternatives = [3]string{
			`SELECT id, name FROM customers WHERE id NOT IN (SELECT customer_id FROM orders WHERE status = 'completed')`,
			strings.Replace(query, " AND o.status = 'completed'", "", 1),
			strings.Replace(query, "NOT EXISTS", "EXISTS", 1),
		}
	case 5:
		task.alternatives = [3]string{
			strings.Replace(query, "x.customer_id = o.customer_id AND ", "", 1),
			strings.Replace(query, "o.total "+operator, "o.total "+map[string]string{">": "<", "<": ">"}[operator], 1),
			strings.Replace(query, "AVG(x.total)", map[string]string{">": "MAX(x.total)", "<": "MIN(x.total)"}[operator], 1),
		}
	case 6:
		task.alternatives = [3]string{
			strings.Replace(query, "DENSE_RANK()", "ROW_NUMBER()", 1), strings.Replace(query, "DENSE_RANK()", "RANK()", 1),
			strings.Replace(query, "PARTITION BY customer_id ", "", 1),
		}
	case 7:
		task.alternatives = [3]string{
			strings.Replace(query, "n > previous", "n >= previous", 1), strings.Replace(query, "LAG(n)", "LEAD(n)", 1),
			strings.Replace(query, "PARTITION BY customer_id ", "", 1),
		}
	}
	return task
}

func (t sqlPlacementTask) question() quizQuestion {
	question := multipleChoice(t.Prompt, append([]string{t.query}, t.alternatives[:]...)...)
	question.SQL = true
	return question
}
