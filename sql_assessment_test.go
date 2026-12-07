package main

import (
	"context"
	"strings"
	"testing"
)

func TestSQLTasksUseExecutableReferences(t *testing.T) {
	for _, seed := range []uint64{0, 31} {
		for index := range assessmentStages {
			task := sqlTask(index, seed)
			if !task.grade(context.Background(), task.query(task.choices[0])) {
				t.Fatalf("reference query %d failed for seed %d", index+1, seed)
			}
			for _, option := range task.choices[1:] {
				if task.grade(context.Background(), task.query(option)) {
					t.Fatalf("equivalent distractor for question %d, seed %d: %s", index+1, seed, option)
				}
			}
		}
	}
}

func TestSQLGraderAcceptsEquivalentReadsAndRejectsIncorrectResults(t *testing.T) {
	ctx := context.Background()
	antiJoin := sqlTask(4, 0)
	if !antiJoin.grade(ctx, `SELECT c.id, c.name FROM customers c WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id=c.id) ORDER BY c.id DESC; -- equivalent`) {
		t.Fatal("expected an equivalent left join to pass independently of row ordering")
	}
	if antiJoin.grade(ctx, `SELECT id, name FROM customers WHERE id NOT IN (SELECT customer_id FROM orders)`) {
		t.Fatal("NOT IN should fail when an order has a NULL customer_id")
	}
	ranking := sqlTask(6, 0)
	if ranking.grade(ctx, ranking.query("RANK() OVER (PARTITION BY customer_id ORDER BY placed_on)")) {
		t.Fatal("order numbering should reject shared ranks for tied dates")
	}
	sorted := sqlTask(1, 0)
	if sorted.grade(ctx, sorted.query(strings.ReplaceAll(sorted.choices[0], "id DESC", "id ASC"))) {
		t.Fatal("the required sort order should distinguish ties")
	}
}

func TestSQLGraderRejectsWritesAndAdditionalStatements(t *testing.T) {
	task := sqlTask(0, 0)
	for _, query := range []string{"", "DELETE FROM orders RETURNING id, total", "PRAGMA table_info(orders)",
		"SELECT name, type FROM sqlite_schema", task.query(task.choices[0]) + " SELECT id, total FROM orders", task.query(task.choices[0]) + " DELETE FROM orders"} {
		if task.grade(context.Background(), query) {
			t.Fatalf("accepted unsupported query %q", query)
		}
	}
}
