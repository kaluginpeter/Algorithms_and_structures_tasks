/*
You are given a 0-indexed string hamsters where hamsters[i] is either:

'H' indicating that there is a hamster at index i, or
'.' indicating that index i is empty.
You will add some number of food buckets at the empty indices in order to feed the hamsters. A hamster can be fed if there is at least one food bucket to its left or to its right. More formally, a hamster at index i can be fed if you place a food bucket at index i - 1 and/or at index i + 1.

Return the minimum number of food buckets you should place at empty indices to feed all the hamsters or -1 if it is impossible to feed all of them.

 

Example 1:


Input: hamsters = "H..H"
Output: 2
Explanation: We place two food buckets at indices 1 and 2.
It can be shown that if we place only one food bucket, one of the hamsters will not be fed.
Example 2:


Input: hamsters = ".H.H."
Output: 1
Explanation: We place one food bucket at index 2.
Example 3:


Input: hamsters = ".HHH."
Output: -1
Explanation: If we place a food bucket at every empty index as shown, the hamster at index 2 will not be able to eat.
 

Constraints:

1 <= hamsters.length <= 105
hamsters[i] is either'H' or '.'.
 

*/
// Solution
// C++ O(N) O(1) Greedy
class Solution {
public:
    int minimumBuckets(string hamsters) {
        size_t n = hamsters.size(), output = 0;
        for (size_t i = 1; i < n - 1; ++i) {
            if (hamsters[i - 1] == 'H' && hamsters[i + 1] == 'H') {
                if (hamsters[i] == 'H') return -1;
                ++output;
                hamsters[i - 1] = '*'; hamsters[i] = '*'; hamsters[i + 1] = '*';
            }
        }
        for (size_t i = 0; i < n; ++i) {
            if (hamsters[i] != 'H') continue;
            ++output;
            if (i && hamsters[i - 1] == '.') continue;
            else if (i + 1 < n && hamsters[i + 1] == '.') hamsters[i + 1] = '*';
            else return -1;
        }
        return (int)output;
    }
};