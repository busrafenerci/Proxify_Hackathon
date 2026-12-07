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
			if !task.grade(context.Background(), task.query) {
				t.Fatalf("reference query %d failed for seed %d", index+1, seed)
			}
			for _, option := range task.alternatives {
				if task.grade(context.Background(), option) {
					t.Fatalf("equivalent distractor for question %d, seed %d: %s", index+1, seed, option)
				}
			}
		}
	}
}

func TestSQLGraderAcceptsEquivalentReadsAndRejectsIncorrectResults(t *testing.T) {
	ctx := context.Background()
	antiJoin := sqlTask(4, 0)
	if !antiJoin.grade(ctx, `SELECT c.id, c.name FROM customers c LEFT JOIN orders o ON o.customer_id=c.id AND o.status='completed' WHERE o.id IS NULL ORDER BY c.id DESC; -- equivalent`) {
		t.Fatal("expected an equivalent left join to pass independently of row ordering")
	}
	if antiJoin.grade(ctx, `SELECT id, name FROM customers WHERE id NOT IN (SELECT customer_id FROM orders WHERE status='completed')`) {
		t.Fatal("NOT IN should fail when a completed order has a NULL customer_id")
	}
	ranking := sqlTask(6, 0)
	if ranking.grade(ctx, strings.ReplaceAll(ranking.query, "DENSE_RANK()", "ROW_NUMBER()")) {
		t.Fatal("ranking should reject answers that drop ties")
	}
	sorted := sqlTask(1, 0)
	if sorted.grade(ctx, strings.ReplaceAll(sorted.query, "id DESC", "id ASC")) {
		t.Fatal("the required sort order should distinguish ties")
	}
}

func TestSQLGraderRejectsWritesAndAdditionalStatements(t *testing.T) {
	task := sqlTask(0, 0)
	for _, query := range []string{"", "DELETE FROM orders RETURNING id, total", "PRAGMA table_info(orders)",
		"SELECT name, type FROM sqlite_schema", task.query + "; SELECT id, total FROM orders", task.query + "; DELETE FROM orders"} {
		if task.grade(context.Background(), query) {
			t.Fatalf("accepted unsupported query %q", query)
		}
	}
}
