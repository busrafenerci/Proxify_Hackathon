package main

import (
	"fmt"
	"math/rand/v2"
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
	case "Golang":
		switch stage {
		case basicQuestion:
			return fmt.Sprintf("In Go, what is %d %% 4?", n), n % 4
		case confirmBasicQuestion:
			return fmt.Sprintf("In Go, what is the value of xs[0] when xs := []int{%d, %d}?", n, n+2), n
		case intermediateQuestion:
			return fmt.Sprintf("In Go, after xs := []int{%d}; ys := xs; ys[0]++, what is xs[0]?", n), n + 1
		default:
			return fmt.Sprintf("In Go, x := %d; defer fmt.Println(x); x++. What number does the deferred call print?", n), n
		}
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
