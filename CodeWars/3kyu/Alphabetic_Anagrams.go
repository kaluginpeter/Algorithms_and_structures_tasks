/*
Consider a "word" as any sequence of capital letters A-Z (not limited to just "dictionary words"). For any word with at least two different letters, there are other words composed of the same letters but in a different order (for instance, STATIONARILY/ANTIROYALIST, which happen to both be dictionary words; for our purposes "AAIILNORSTTY" is also a "word" composed of the same letters as these two).

We can then assign a number to every word, based on where it falls in an alphabetically sorted list of all words made up of the same group of letters. One way to do this would be to generate the entire list of words and find the desired one, but this would be slow if the word is long.

Given a word, return its number. Your function should be able to accept any word 25 letters or less in length (possibly with some letters repeated), and take no more than 500 milliseconds to run. To compare, when the solution code runs the 27 test cases in JS, it takes 101ms.

For very large words, you'll run into number precision issues in JS (if the word's position is greater than 2^53). For the JS tests with large positions, there's some leeway (.000000001%). If you feel like you're getting it right for the smaller ranks, and only failing by rounding on the larger, submit a couple more times and see if it takes.

Python, Java and Haskell have arbitrary integer precision, so you must be precise in those languages (unless someone corrects me).

C# is using a long, which may not have the best precision, but the tests are locked so we can't change it.

Sample words, with their rank:
ABAB = 2
AAAB = 1
BAAA = 4
QUESTION = 24572
BOOKKEEPER = 10743

MathematicsLogicStringsAlgorithms
*/
// Solution
package kata

import "math/big"

var fact [26]*big.Int

func init() {
	fact[0] = big.NewInt(1)
	for i := 1; i < len(fact); i++ {
		fact[i] = new(big.Int).Mul(fact[i-1], big.NewInt(int64(i)))
	}
}

func arrangements(cnt *[26]int, rem int) *big.Int {
	res := new(big.Int).Set(fact[rem])
	for _, c := range cnt {
		if c > 1 {
			res.Div(res, fact[c])
		}
	}
	return res
}

func ListPosition(word string) *big.Int {
	var cnt [26]int
	for i := 0; i < len(word); i++ {
		cnt[word[i]-'A']++
	}
	rank := big.NewInt(1)
	for i := 0; i < len(word); i++ {
		cur := int(word[i] - 'A')
		rem := len(word) - i
		for c := 0; c < cur; c++ {
			if cnt[c] == 0 {
				continue
			}
			cnt[c]--
			rank.Add(rank, arrangements(&cnt, rem-1))
			cnt[c]++
		}
		cnt[cur]--
	}
	return rank
}