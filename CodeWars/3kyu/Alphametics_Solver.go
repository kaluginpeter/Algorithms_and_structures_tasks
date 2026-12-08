/*
Alphametics is a type of cryptarithm in which a set of words is written down in the form of a long addition sum or some other mathematical problem. The objective is to replace the letters of the alphabet with decimal digits to make a valid arithmetic sum.

For this kata, your objective is to write a function that accepts an alphametic equation in the form of a single-line string and returns a valid arithmetic equation in the form of a single-line string.

Test Examples
INPUT:    "SEND + MORE = MONEY"
SOLUTION: "9567 + 1085 = 10652"

INPUT:    "ELEVEN + NINE + FIVE + FIVE = THIRTY"
SOLUTION: "797275 + 5057 + 4027 + 4027 = 810386"
Some puzzles may have multiple valid solutions; your function only needs to return one

BIG + CAT = LION
403 + 679 = 1082
326 + 954 = 1280
304 + 758 = 1062
...etc.
Technical Details
All alphabetic letters in the input will be uppercase
Each unique letter may only be assigned to one unique digit
As a corollary to the above, there will be a maximum of 10 unique letters in any given test
No leading zeroes
The equations will only deal with addition with multiple summands on the left side and one term on the right side
The number of summands will range between 2 and 7, inclusive
The length of each summand will range from 2 to 8 characters, inclusive
All test cases will be valid and will have one or more possible solutions
Full Test Suite: 15 fixed tests, 21 random tests for Python and Ruby / 18 random tests for JavaScript / 28 random tests for Go and C# / 136 random tests for Java / 72 random tests for Kotlin
Optimize your code -- a naive, brute-force algorithm may time out before the first test completes
For JavaScript, module and require are disabled, and most prototypes are frozen (except Array and Function)
For Python, module imports are prohibited
Python users: Due to the performance of the Python runner, it is advised to attempt solving this kata in another language besides Python.
Use Python 3.6+ for the Python translation
If you enjoyed this kata, be sure to check out my other katas

PuzzlesPerformanceCryptographyAlgorithms
*/
// Solution
package kata

import (
	"sort"
	"strings"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func Alphametics(s string) string {
	parts := strings.Split(s, " = ")
	terms := strings.Split(parts[0], " + ")
	result := parts[1]

	coef := map[byte]int64{}
	leading := map[byte]bool{}
	add := func(word string, sign int64) {
		p := int64(1)
		for i := len(word) - 1; i >= 0; i-- {
			coef[word[i]] += sign * p
			p *= 10
		}
		leading[word[0]] = true
	}
	for _, t := range terms {
		add(t, 1)
	}
	add(result, -1)

	letters := make([]byte, 0, len(coef))
	for l := range coef {
		letters = append(letters, l)
	}
	sort.Slice(letters, func(i, j int) bool {
		ci, cj := abs(coef[letters[i]]), abs(coef[letters[j]])
		if ci != cj {
			return ci > cj
		}
		return letters[i] < letters[j]
	})
	n := len(letters)
	w := make([]int64, n)
	rest := make([]int64, n+1)
	for i, l := range letters {
		w[i] = coef[l]
	}
	for i := n - 1; i >= 0; i-- {
		rest[i] = rest[i+1] + abs(w[i])*9
	}

	digit := make([]int, n)
	var dfs func(i int, used int, sum int64) bool
	dfs = func(i int, used int, sum int64) bool {
		if i == n {
			return sum == 0
		}
		if abs(sum) > rest[i] {
			return false
		}
		for d := 0; d <= 9; d++ {
			if used&(1<<d) != 0 || (d == 0 && leading[letters[i]]) {
				continue
			}
			digit[i] = d
			if dfs(i+1, used|1<<d, sum+w[i]*int64(d)) {
				return true
			}
		}
		return false
	}
	if !dfs(0, 0, 0) {
		return ""
	}
	val := map[byte]byte{}
	for i, l := range letters {
		val[l] = byte('0' + digit[i])
	}
	out := []byte(s)
	for i, c := range out {
		if v, ok := val[c]; ok {
			out[i] = v
		}
	}
	return string(out)
}