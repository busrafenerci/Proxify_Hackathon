package main

import (
	"fmt"
	"strings"
)

type sqlPlacementTask struct {
	prompt  string
	snippet string
	choices [4]string
	seed    uint64
	ordered bool
}

func sqlTask(index int, seed uint64) sqlPlacementTask {
	status := []string{"completed", "canceled"}[seed%2]
	limit := 2 + seed%3
	minimum := 2 + seed%2
	tasks := [assessmentLength]sqlPlacementTask{
		{prompt: "Which filter keeps only " + status + " orders?", snippet: "SELECT id, total FROM orders\n___;",
			choices: [4]string{fmt.Sprintf("WHERE status = '%s'", status), fmt.Sprintf("WHERE status <> '%s'", status), "WHERE status IS NULL", "WHERE total IS NOT NULL"}},
		{prompt: "Show newest completed orders first. On ties, show the larger id first.",
			snippet: fmt.Sprintf("SELECT id, placed_on FROM orders\nWHERE status = 'completed'\n___\nLIMIT %d;", limit), ordered: true,
			choices: [4]string{"ORDER BY placed_on DESC, id DESC", "ORDER BY placed_on ASC, id DESC", "ORDER BY placed_on DESC, id ASC", "ORDER BY id DESC"}},
		{prompt: "Match each order to its customer.", snippet: "SELECT o.id, c.name FROM orders o\nJOIN customers c ON ___;",
			choices: [4]string{"c.id = o.customer_id", "c.id = o.id", "c.id <> o.customer_id", "c.name = o.status"}},
		{prompt: fmt.Sprintf("Keep customers with at least %d completed orders.", minimum),
			snippet: "SELECT customer_id, COUNT(*)\nFROM orders\nWHERE status = 'completed'\n  AND customer_id IS NOT NULL\nGROUP BY customer_id\n___;",
			choices: [4]string{fmt.Sprintf("HAVING COUNT(*) >= %d", minimum), fmt.Sprintf("HAVING COUNT(*) > %d", minimum),
				fmt.Sprintf("HAVING COUNT(*) < %d", minimum), fmt.Sprintf("HAVING COUNT(*) = %d", minimum)}},
		{prompt: "Find customers with no orders.", snippet: "SELECT c.id, c.name FROM customers c\nLEFT JOIN orders o ON o.customer_id = c.id\nWHERE ___;",
			choices: [4]string{"o.id IS NULL", "o.id IS NOT NULL", "o.status = 'canceled'", "c.id IS NULL"}},
		{prompt: "Count distinct customers with completed orders.", snippet: "SELECT ___ FROM orders\nWHERE status = 'completed';",
			choices: [4]string{"COUNT(DISTINCT customer_id)", "COUNT(customer_id)", "COUNT(*)", "COUNT(DISTINCT status)"}},
		{prompt: "Number each customer's orders by date, oldest first. Break ties by id.",
			snippet: "SELECT customer_id, id,\n  ___ AS order_number\nFROM orders\nWHERE customer_id IS NOT NULL\nORDER BY customer_id, order_number;", ordered: true,
			choices: [4]string{"ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY placed_on, id)", "ROW_NUMBER() OVER (ORDER BY placed_on, id)",
				"ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY placed_on DESC, id)", "RANK() OVER (PARTITION BY customer_id ORDER BY placed_on)"}},
		{prompt: "Show the previous completed order total for the same customer, by date then id.",
			snippet: "SELECT customer_id, id,\n  ___ AS previous_total\nFROM orders\nWHERE customer_id IS NOT NULL\n  AND status = 'completed'\nORDER BY customer_id, placed_on, id;", ordered: true,
			choices: [4]string{"LAG(total) OVER (PARTITION BY customer_id ORDER BY placed_on, id)",
				"LEAD(total) OVER (PARTITION BY customer_id ORDER BY placed_on, id)", "LAG(total) OVER (ORDER BY placed_on, id)",
				"FIRST_VALUE(total) OVER (PARTITION BY customer_id ORDER BY placed_on, id)"}},
	}
	task := tasks[index]
	task.seed = seed
	return task
}

func (t sqlPlacementTask) query(choice string) string {
	return strings.Replace(t.snippet, "___", choice, 1)
}

func (t sqlPlacementTask) question() quizQuestion {
	question := multipleChoice(t.prompt, t.choices[:]...)
	question.SQL = true
	question.Snippet = t.snippet
	return question
}
