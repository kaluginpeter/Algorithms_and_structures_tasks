/*
You are given a 2D integer array items, where items[i] = [factori, pricei] represents the ith item. You are also given an integer budget.

There are unlimited copies of each item available for purchase. You may buy any number of copies of any items such that the total cost of the purchased copies is at most budget.

After buying items, you may receive free copies according to the following rules:

Each purchased copy of item i can give you at most one free copy of another item j.
The free item must satisfy i != j and factori divides factorj.
For each ordered pair (i, j), you can receive a free copy of item j from purchases of item i at most once, regardless of how many copies of item i you buy.
The same item j can be received multiple times for free if it is received from purchases of different item types.
Return the maximum total number of item copies you can obtain, including both purchased copies and free copies, while spending at most budget on purchased items.

 

Example 1:

Input: items = [[1,6],[2,4],[3,5]], budget = 19

Output: 5

Explanation:

You can buy 2 copies of item 0 and 1 copy of item 1 for a total cost of 2 * 6 + 4 = 16, which is not greater than budget = 19.
One purchased copy of item 0 gives 1 free copy of item 1, because factor0 = 1 divides factor1 = 2.
The other purchased copy of item 0 gives 1 free copy of item 2, because factor0 = 1 divides factor2 = 3.
You leave with 3 purchased copies and 2 free copies, for a total of 5 item copies.
Example 2:

Input: items = [[2,8],[1,10],[6,6],[4,12],[5,20],[5,17]], budget = 35

Output: 7

Explanation:

You can buy 2 copies of item 0, 1 copy of item 1, and 1 copy of item 2 for a total cost of 2 * 8 + 10 + 6 = 32, which is not greater than budget = 35.
One purchased copy of item 0 gives 1 free copy of item 2, because factor0 = 2 divides factor2 = 6.
The other purchased copy of item 0 gives 1 free copy of item 3, because factor0 = 2 divides factor3 = 4.
The purchased copy of item 1 gives 1 free copy of item 2, because factor1 = 1 divides factor2 = 6.
Buying item 2 gives no free copy, because factor2 = 6 does not divide the factor of any other item.
You leave with 4 purchased copies and 3 free copies, for a total of 7 item copies.
 

Constraints:

1 <= items.length <= 105
items[i] = [factori, pricei]
1 <= factori <= items.length
1 <= pricei <= 109
1 <= budget <= 109
 

*/
// Solution
// C++ O(Nsqrt(N) + NlogN) O(N) Math
class Solution {
public:
    int maximumSaleItems(vector<vector<int>>& items, int budget) {
        size_t n = items.size();
        std::vector<long long> gifts(n + 1, 0), factors(n + 1, 0), extras(n + 1, 0);
        std::sort(items.begin(), items.end(), std::greater<std::vector<int>>{});
        int cheapest = 1e9 + 1;
        for (size_t i = 0; i < n; ++i) {
            size_t j = i + 1;
            while (j < n && items[i][0] == items[j][0]) ++j;
            int dup = j - i;
            extras[items[i][0]] = dup;

            if (factors[items[i][0]]) gifts[items[i][0]] += factors[items[i][0]] * dup;
            gifts[items[i][0]] += (long long)dup * (dup - 1);
            int tmp = 1;
            while (tmp * tmp <= items[i][0]) {
                if (items[i][0] % tmp == 0) {
                    factors[tmp] += dup;
                    if (tmp != items[i][0] / tmp) factors[items[i][0] / tmp] += dup;
                }
                ++tmp;
            }
            if (items[i][1] < cheapest) cheapest = items[i][1];
            while (dup - 1) {
                if (items[++i][1] < cheapest) cheapest = items[i][1];
                --dup;
            }
        }
        std::sort(items.begin(), items.end(), [](const std::vector<int>& x, const std::vector<int>& y) {
            return x[1] < y[1];
        });
        int output = 0;
        for (size_t i = 0; i < n && budget; ++i) {
            if (!gifts[items[i][0]]) continue;
            if (items[i][1] <= budget && (cheapest << 1) > items[i][1]) {
                int canTake = (int)std::min((long long)budget / items[i][1], gifts[items[i][0]] / extras[items[i][0]]);
                gifts[items[i][0]] -= canTake;
                --extras[items[i][0]];
                budget -= canTake * items[i][1];
                output += canTake << 1;
            }
        }
        return output + budget / cheapest;
    }
};
// Let's look at the constraints
// We have 1 <= items.length <= 10^5, which is means
// that we have to <= O(NlogN) solution
// If we look at the problem statement carefully, we can observe
// that for "taking maximum number of items" we can just use
// greedy strategy for taking "the cheapest one". So dynamic programming
// is redunand here. Now here comes the case of "gift".
// But we can handle it simply by checking: is 2x > y? Where "x" is the
// cheapest item and "y" is the items with gift. If so, we will take that "y"
// else just take as much "x"es as we can. Also we cannot use simple simulation of process
// 'cause with given 1 <= budget <= 10^9 and 1 <= price <= 10^9 there can be budget=10^9
// and price=1 which is O(10^9) number of operations.
// So just check the cheapest one items with every item that have a gift(at most 10^5 choices)
// then just take all cheapest items
// Another problem "how to find that item have a gift?"
// Since items.length is up to 10^5 we cannot use N^2 algorithm here
// But let's observe that 1 <= items[i] <= 10^5. Then we can decompose each pair into divisors
// for sqrt(10^5) in worst case and by checking all his divisors, simply find a factor of it
// So let's fistly collect all gifts for a O(Nsqrt(N)) time then find a cheapest one and then
// compare with each item with gift and take as much as we can cheapest one
// The overall complexity is O(Nsqrt(N) + Nlog(N))
// The memory complexity is O(N)