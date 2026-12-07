package main

import (
	"fmt"
	"strconv"
)

func goPlacementExample(q quiz, n int) quizQuestion {
	variant := (q.Answered + q.TopicSet) % 4
	var code, answer string
	var wrong []string
	switch q.stage() {
	case intermediateQuestion:
		switch variant {
		case 0:
			code = fmt.Sprintf("xs := []int{%d, %d}\nys := append(xs[:1], %d)\nfmt.Print(xs[1], len(ys))", n, n+1, n+3)
			answer = fmt.Sprintf("%d 2", n+3)
			wrong = []string{fmt.Sprintf("%d 2", n+1), fmt.Sprintf("%d 1", n+3), fmt.Sprintf("%d 3", n+3)}
		case 1:
			code = fmt.Sprintf("x := %d\nreset := func(p *int) { v := %d; p = &v }\nreset(&x)\nfmt.Print(x)", n, n+3)
			answer = strconv.Itoa(n)
			wrong = []string{strconv.Itoa(n + 3), "0", "It panics"}
		case 2:
			code = fmt.Sprintf("counts := map[string]int{\"present\": %d}\ncounts[\"missing\"]++\ncount, ok := counts[\"missing\"]\nfmt.Print(count, ok, len(counts))", n)
			answer = "1 true 2"
			wrong = []string{"0 false 1", "1 false 1", "0 true 2"}
		default:
			code = fmt.Sprintf("func run() (result int) {\n    defer func() { result++ }()\n    return %d\n}\n\nfmt.Print(run())", n)
			answer = strconv.Itoa(n + 1)
			wrong = []string{strconv.Itoa(n), "0", "It panics"}
		}
	case advancedQuestion:
		switch variant {
		case 0:
			code = fmt.Sprintf("var p *int\nvar v any = p\n_, hasType := v.(*int)\nfmt.Print(v == nil, hasType, %d)", n)
			answer = fmt.Sprintf("false true %d", n)
			wrong = []string{fmt.Sprintf("true true %d", n), fmt.Sprintf("false false %d", n), fmt.Sprintf("true false %d", n)}
		case 1:
			code = fmt.Sprintf("c := make(chan int, 1)\nc <- %d\nclose(c)\na, okA := <-c\nb, okB := <-c\nfmt.Print(a, okA, b, okB)", n)
			answer = fmt.Sprintf("%d true 0 false", n)
			wrong = []string{fmt.Sprintf("%d false 0 false", n), fmt.Sprintf("%d true 0 true", n), "The receive from the closed channel panics"}
		case 2:
			code = fmt.Sprintf("var reads int\nfunc next() int { reads++; return reads }\n\nselect {\ncase <-make(chan int):\ncase make(chan int) <- next():\ndefault:\n    fmt.Print(reads, %d)\n}", n)
			answer = fmt.Sprintf("1 %d", n)
			wrong = []string{fmt.Sprintf("0 %d", n), fmt.Sprintf("2 %d", n), "It blocks indefinitely"}
		default:
			code = fmt.Sprintf("type T struct{}\nfunc (*T) Run() {}\n\nvar a any = T{}\nvar b any = &T{}\n_, okA := a.(interface{ Run() })\n_, okB := b.(interface{ Run() })\nfmt.Print(okA, okB, %d)", n)
			answer = fmt.Sprintf("false true %d", n)
			wrong = []string{fmt.Sprintf("true true %d", n), fmt.Sprintf("false false %d", n), fmt.Sprintf("true false %d", n)}
		}
	default:
		switch variant {
		case 0:
			code = fmt.Sprintf("var count int\nvar ready bool\nfmt.Print(count, ready, %d)", n)
			answer = fmt.Sprintf("0 false %d", n)
			wrong = []string{fmt.Sprintf("0 true %d", n), fmt.Sprintf("nil false %d", n), "It does not compile"}
		case 1:
			code = fmt.Sprintf("xs := make([]int, %d, %d)\nfmt.Print(len(xs), cap(xs))", n, n+2)
			answer = fmt.Sprintf("%d %d", n, n+2)
			wrong = []string{fmt.Sprintf("%d %d", n+2, n), fmt.Sprintf("%d %d", n, n), fmt.Sprintf("%d %d", n+2, n+2)}
		case 2:
			code = fmt.Sprintf("m := map[string]int{\"stored\": %d}\nvalue, ok := m[\"missing\"]\nfmt.Print(value, ok)", n)
			answer = "0 false"
			wrong = []string{fmt.Sprintf("%d true", n), "0 true", "Looking up a missing key panics"}
		default:
			code = fmt.Sprintf("type Box struct { Count int }\nb := Box{Count: %d}\nc := b\nc.Count = %d\nfmt.Print(b.Count, c.Count)", n, n+3)
			answer = fmt.Sprintf("%d %d", n, n+3)
			wrong = []string{fmt.Sprintf("%d %d", n+3, n+3), fmt.Sprintf("%d %d", n, n), fmt.Sprintf("%d %d", n+3, n)}
		}
	}
	return multipleChoice("What values does fmt.Print receive, in order?\n\n"+code, append([]string{answer}, wrong...)...)
}
