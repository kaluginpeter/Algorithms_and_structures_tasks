/*
There are n bulbs that are initially off. You first turn on all the bulbs, then you turn off every second bulb.

On the third round, you toggle every third bulb (turning on if it's off or turning off if it's on). For the ith round, you toggle every i bulb. For the nth round, you only toggle the last bulb.

Return the number of bulbs that are on after n rounds.

 

Example 1:


Input: n = 3
Output: 1
Explanation: At first, the three bulbs are [off, off, off].
After the first round, the three bulbs are [on, on, on].
After the second round, the three bulbs are [on, off, on].
After the third round, the three bulbs are [on, off, off]. 
So you should return 1 because there is only one bulb is on.
Example 2:

Input: n = 0
Output: 0
Example 3:

Input: n = 1
Output: 1
 

Constraints:

0 <= n <= 109
*/
// Solution
// C++ O(sqrt(N)) O(1) Math
class Solution {
public:
    int bulbSwitch(int n) {
        int output = 0;
        while (1LL * output * output <= n) ++output;
        return --output;
    }
};
// Decompose the n into factors
// n = 14

//                                        14
//                                     13
//                                  12
//                               11
//                            10
//                         9
//                      8 
//                   7                    7
//                6                 6
//             5              5
//          4           4           4
//       3        3        3        3   
//    2     2     2     2     2     2     2
// *  *  *  *  *  *  *  *  *  *  *  *  *  *
// 0  1  1  2  1  3  1  3  2  3  1  5  1  3
//
// As you can see only even number of steps was made on square numbers