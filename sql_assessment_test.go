package main

import (
	"context"
	"strings"
	"testing"
)

func TestSQLTasksUseExecutableReferences(t *testing.T) {
	for _, seed := range []uint64{0, 31} {
		for index := range sqlStages {
			task := sqlTask(index, seed)
			if !task.grade(context.Background(), task.query) {
				t.Fatalf("reference query %d failed for seed %d", index+1, seed)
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

func TestSQLAssessmentIncreasesDifficultyWithoutSkippingAndUpdatesVersion(t *testing.T) {
	for _, tc := range []struct {
		answers [8]bool
		level   string
	}{
		{[8]bool{}, "foundations"},
		{[8]bool{true, true, true, true, false, false, true, true}, "beginner"},
		{[8]bool{true, true, true, true, false, true, false, false}, "intermediate"},
		{[8]bool{true, true, true, true, true, true, true, true}, "advanced"},
	} {
		a := app{}
		a.showQuestion(quiz{Language: "SQL", SQLSeed: 7})
		for index, correct := range tc.answers {
			if a.quiz.Stage != sqlStages[index] || a.quiz.Current.SQL == nil || len(a.quiz.Current.Options) != 0 {
				t.Fatalf("unexpected SQL question at index %d: %+v", index, a.quiz)
			}
			next := *a.quiz
			result, done := next.answer(correct)
			if index < 7 {
				a.showQuestion(next)
			} else if !done || result.Level != tc.level || result.Version != assessmentVersionFor("SQL") {
				t.Fatalf("got %+v, want level %q and current SQL version", result, tc.level)
			}
		}
	}
	skills := assessedSkills(map[string]assessmentResult{
		"sql": {Level: "intermediate", Version: assessmentVersion}, "golang": {Level: "beginner", Version: assessmentVersion},
	})
	if skills["sql"] != "" || skills["golang"] != "beginner" {
		t.Fatalf("expected only the old SQL placement to require reassessment, got %v", skills)
	}
}
