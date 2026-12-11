/*
You are given two strings s and t consisting of lowercase English letters.

You may choose at most one index in s and replace the character at that index with any lowercase English letter.

Return true if it is possible to make s a subsequence of t; otherwise, return false.

 

Example 1:

Input: s = "cat", t = "chat"

Output: true

Explanation:

Replace s[1] from 'a' to 'h'. The resulting string is "cht".
"cht" is a subsequence of "chat" because we can match 'c', 'h', and 't' in order.
Example 2:

Input: s = "plane", t = "apple"

Output: false

Explanation:

The characters 'p', 'l', and 'e' can be matched in t, but the remaining characters cannot be matched while preserving the required order.
Even after replacing any one character in s, it is impossible to make s a subsequence of t.
 

Constraints:

1 <= s.length, t.length <= 105
s and t consist only of lowercase English letters.
*/
// Solution
// C++ O(N + M) O(M) HashMap MonotonicStack
class Solution {
public:
    bool canMakeSubsequence(string s, string t) {
        size_t n = s.size(), m = t.size();
        if (n > m) return false;
        std::array<std::vector<size_t>, 26> hashmap{};
        for (size_t j = 0; j < m; ++j) {
            hashmap[t[j] - 'a'].push_back(j);
        }
        size_t nextLVP = m; // dummy node;
        bool isSkipped = false;
        for (size_t i = n; i > 0; --i) {
            while (!hashmap[s[i - 1] - 'a'].empty() && hashmap[s[i - 1] - 'a'].back() >= nextLVP) {
                hashmap[s[i - 1] - 'a'].pop_back();
            }
            if (hashmap[s[i - 1] - 'a'].empty()) { // cannot find a matching character
                if (!isSkipped) {
                    isSkipped = true;
                    // if we out LVP is on the begging of "t"(nextLVP == 0) and we
                    // need to make a skip, basically that means that we cannot
                    // make from 's' subsequence in 't'
                    if (!nextLVP) return false;
                    --nextLVP;
                } else return false; // already skipped some move
            } else {
                // We should skip the i'th index if his LVP is less than i,
                // cause we need to find a matching for [0:i) remaining characters in "s"
                size_t curLVP = hashmap[s[i - 1] - 'a'].back();
                if (curLVP < i - 1) {
                    if (isSkipped || curLVP + 1 >= nextLVP) return false;
                    isSkipped = true;
                    --nextLVP;
                } else nextLVP = hashmap[s[i - 1] - 'a'].back();
            }
        }
        return true;
    }
};

// Let's look at the constraints: 1 <= N <= M <= 10^5 (case when N > M we can early prune)
// since it impossible to make "s" a subsequence of "t" when N > M
// We need to build something to <= O(NlogN)
// The constraints are allow us to skip at most one character
// So the problem here not states as "find each correspecing character from S in T with
// at most one skip"

// Now is the question "when we can make a skip?"

// Let's name Last Valid Pair(LVP)(i) as term that
// LVP(i) gives some 0 <= j <= M such that s[i] = t[j] when j != M
// In other words the LVP(i) denotes the last index in "t" when we can find
// a corresponding(matching) character for s[i] and if there isn't any, then LVP(i) = M
// Then consider the next cases:
// If for i'th character the LVP is M then
// it means that i'th character doesnt have a valid pair at all
// and obviously we only have at most one that case amongst all 0 <= N - 1
// since we can only skip at most one character.
// Then for i-1'th chacater LVP should be strictly less than LVP for i'th
// cause if LVP(i-1) is >= LVP(i) it basically means that we cannot form LVP for i'th character
// If we cannot find LVP(i - 1) then we will denote LVP(i - 1) as equal to M

// Another question: "How to quickly find a LVP for 0 <= i < N?"

// Since we care about the order of indeces that represent occurences of some character
// let's use "monotonic stack" + "hashmap" idea.
// For each unique character in "t" we will store each occurences
// Then iterating backward from the end of "s" string we will try to "fit" LVP(i)
// such that LVP(i) < LVP(i + 1). For edge case, when i == N - 1,
// we can simple make N + 1 dummy LVP as M(the furthest point)
// By default the value for LVP array is M for all 0 <= i < N(plus M + 1 for N dummy index)
// We will pop hashmap[s[i]] until LVP(i) >= LVP(i + 1) and we either find LVP(i)
// or we need to count it as skipped

// Ok, the final queation is "How to use that idea to validate a string?"
// Since we only need to give a discrete boolean answer, we don't need to actually build
// a subsequence.
// Let's just check our LVP "overlapping".
// When we find a LVP(i) such that his value is >= LVP(i + 1)
// we mark a boolean flag that represent a skipping move.
// And when we meet second "i'th" that we need to skip AND our flag is already set
// it basically means that we need to skip more than once to form "s" as a subsequence of "t"
// so in that case the answer is "false" or "true" vice versa if we tranverse the entire string

// Time complexity is O(N + M)
// Memory complexity is O(M)