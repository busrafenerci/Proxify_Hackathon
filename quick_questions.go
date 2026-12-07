package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
)

// Practice questions use small code examples with answers computed in Go.
// The values vary without changing the concept being assessed.
func practiceQuestion(language string, stage int, recent []string) quizQuestion {
	n := rand.IntN(500) + 5
	for {
		prompt, answer := practiceExample(language, stage, n)
		duplicate := false
		for _, previous := range recent {
			if goalWords(previous) == goalWords(prompt) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			options := []string{strconv.Itoa(answer), strconv.Itoa(answer - 1), strconv.Itoa(answer + 1)}
			correct := rand.IntN(len(options))
			options[0], options[correct] = options[correct], options[0]
			return quizQuestion{Prompt: prompt, Options: options, Correct: correct}
		}
		n++
	}
}

func practiceExample(language string, stage, n int) (string, int) {
	switch language {
	case "Java":
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("In Java, what does System.out.println(%d / 2) print?", 2*n+1), n
		case confirmBasicQuestion:
			return fmt.Sprintf("In Java, if int[] xs = {%d, %d}, what is xs[1]?", n, n+2), n + 2
		case intermediateQuestion:
			return fmt.Sprintf("In Java, if int[] a = {%d}; int[] b = a; b[0]++; what is a[0]?", n), n + 1
		default:
			return fmt.Sprintf("Java overloads f(long) to return %d and f(Integer) to return %d. What does f(1) return?", n, n+2), n
		}
	case "Kotlin":
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("In Kotlin, what is %d / 2 when both operands are Int?", 2*n+1), n
		case confirmBasicQuestion:
			return fmt.Sprintf("In Kotlin, what is listOf(%d, %d)[1]?", n, n+2), n + 2
		case intermediateQuestion:
			return fmt.Sprintf("In Kotlin, if val x: Int? = null, what is x?.plus(1) ?: %d?", n), n
		default:
			return fmt.Sprintf("In Kotlin, a Box member f() returns %d and an extension fun Box.f() returns %d. Which value does Box().f() return?", n, n+2), n
		}
	case "Python":
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("In Python, what is [%d, %d][-1]?", n, n+2), n + 2
		case confirmBasicQuestion:
			return fmt.Sprintf("In Python, what is %d // 2?", 2*n+1), n
		case intermediateQuestion:
			return fmt.Sprintf("In Python, what is the value of {'count': %d}.get('missing', %d)?", n, n+2), n + 2
		default:
			return fmt.Sprintf("In Python, x = %d, then f = lambda: x, then x += 1. What does f() return?", n), n + 1
		}
	case "SQL":
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("A SQL query returns one row with SELECT %d + 2 AS result. What is result?", n), n + 2
		case confirmBasicQuestion:
			return fmt.Sprintf("A SQL table has rows with score %d and %d. What score passes WHERE score > %d?", n, n+2, n), n + 2
		case intermediateQuestion:
			return fmt.Sprintf("A SQL table has rows with amount %d, %d and NULL. What does SUM(amount) return?", n, n+1), 2*n + 1
		default:
			return fmt.Sprintf("A SQL table has values %d, %d and %d. What is DENSE_RANK() OVER (ORDER BY value) for the largest value?", n, n, n+1), 2
		}
	default: // JavaScript and TypeScript share these runtime semantics.
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("In %s, what is [%d, %d][0]?", language, n, n+2), n
		case confirmBasicQuestion:
			return fmt.Sprintf("In %s, what is %d %% 4?", language, n), n % 4
		case intermediateQuestion:
			return fmt.Sprintf("In %s, what is [%d, %d].map(x => x + 1)[1]?", language, n, n+2), n + 3
		default:
			return fmt.Sprintf("In %s, let x = %d; const read = () => x; x++; What does read() return?", language, n), n + 1
		}
	}
}

func goPlacementQuestion(q quiz, recent []string) quizQuestion {
	n := rand.IntN(30) + 2
	for {
		question := goPlacementExample(q, n)
		if !slices.Contains(recent, question.Prompt) {
			return question
		}
		n++
	}
}

func goPlacementExample(q quiz, n int) quizQuestion {
	variant := (q.Answered + q.TopicSet) % 4
	var code, answer string
	switch q.Stage {
	case intermediateQuestion:
		switch variant {
		case 0:
			code = fmt.Sprintf("xs := []int{%d, %d}\nys := append(xs[:1], %d)\nfmt.Print(xs[1], len(ys))", n, n+1, n+3)
			answer = fmt.Sprintf("%d 2", n+3)
		case 1:
			code = fmt.Sprintf("x := %d\nreset := func(p *int) { v := %d; p = &v }\nreset(&x)\nfmt.Print(x)", n, n+3)
			answer = strconv.Itoa(n)
		case 2:
			code = fmt.Sprintf("counts := map[string]int{\"present\": %d}\ncounts[\"missing\"]++\ncount, ok := counts[\"missing\"]\nfmt.Print(count, ok, len(counts))", n)
			answer = "1 true 2"
		default:
			code = fmt.Sprintf("func run() (result int) {\n    defer func() { result++ }()\n    return %d\n}\n\nfmt.Print(run())", n)
			answer = strconv.Itoa(n + 1)
		}
	case advancedQuestion:
		switch variant {
		case 0:
			code = fmt.Sprintf("var p *int\nvar v any = p\n_, hasType := v.(*int)\nfmt.Print(v == nil, hasType, %d)", n)
			answer = fmt.Sprintf("false true %d", n)
		case 1:
			code = fmt.Sprintf("c := make(chan int, 1)\nc <- %d\nclose(c)\na, okA := <-c\nb, okB := <-c\nfmt.Print(a, okA, b, okB)", n)
			answer = fmt.Sprintf("%d true 0 false", n)
		case 2:
			code = fmt.Sprintf("var reads int\nfunc next() int { reads++; return reads }\n\nselect {\ncase <-make(chan int):\ncase make(chan int) <- next():\ndefault:\n    fmt.Print(reads, %d)\n}", n)
			answer = fmt.Sprintf("1 %d", n)
		default:
			code = fmt.Sprintf("type T struct{}\nfunc (*T) Run() {}\n\nvar a any = T{}\nvar b any = &T{}\n_, okA := a.(interface{ Run() })\n_, okB := b.(interface{ Run() })\nfmt.Print(okA, okB, %d)", n)
			answer = fmt.Sprintf("false true %d", n)
		}
	default:
		switch variant {
		case 0:
			code = fmt.Sprintf("var count int\nvar ready bool\nfmt.Print(count, ready, %d)", n)
			answer = fmt.Sprintf("0 false %d", n)
		case 1:
			code = fmt.Sprintf("xs := make([]int, %d, %d)\nfmt.Print(len(xs), cap(xs))", n, n+2)
			answer = fmt.Sprintf("%d %d", n, n+2)
		case 2:
			code = fmt.Sprintf("m := map[string]int{\"stored\": %d}\nvalue, ok := m[\"missing\"]\nfmt.Print(value, ok)", n)
			answer = "0 false"
		default:
			code = fmt.Sprintf("type Box struct { Count int }\nb := Box{Count: %d}\nc := b\nc.Count = %d\nfmt.Print(b.Count, c.Count)", n, n+3)
			answer = fmt.Sprintf("%d %d", n, n+3)
		}
	}
	return quizQuestion{Prompt: "What values does fmt.Print receive, in order?\n\n" + code, WrittenAnswer: answer}
}
