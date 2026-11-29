/*
You are given an integer n indicating the number of people in a network. Each person is labeled from 0 to n - 1.

You are also given a 0-indexed 2D integer array restrictions, where restrictions[i] = [xi, yi] means that person xi and person yi cannot become friends, either directly or indirectly through other people.

Initially, no one is friends with each other. You are given a list of friend requests as a 0-indexed 2D integer array requests, where requests[j] = [uj, vj] is a friend request between person uj and person vj.

A friend request is successful if uj and vj can be friends. Each friend request is processed in the given order (i.e., requests[j] occurs before requests[j + 1]), and upon a successful request, uj and vj become direct friends for all future friend requests.

Return a boolean array result, where each result[j] is true if the jth friend request is successful or false if it is not.

Note: If uj and vj are already direct friends, the request is still successful.

 

Example 1:

Input: n = 3, restrictions = [[0,1]], requests = [[0,2],[2,1]]
Output: [true,false]
Explanation:
Request 0: Person 0 and person 2 can be friends, so they become direct friends. 
Request 1: Person 2 and person 1 cannot be friends since person 0 and person 1 would be indirect friends (1--2--0).
Example 2:

Input: n = 3, restrictions = [[0,1]], requests = [[1,2],[0,2]]
Output: [true,false]
Explanation:
Request 0: Person 1 and person 2 can be friends, so they become direct friends.
Request 1: Person 0 and person 2 cannot be friends since person 0 and person 1 would be indirect friends (0--2--1).
Example 3:

Input: n = 5, restrictions = [[0,1],[1,2],[2,3]], requests = [[0,4],[1,2],[3,1],[3,4]]
Output: [true,false,true,false]
Explanation:
Request 0: Person 0 and person 4 can be friends, so they become direct friends.
Request 1: Person 1 and person 2 cannot be friends since they are directly restricted.
Request 2: Person 3 and person 1 can be friends, so they become direct friends.
Request 3: Person 3 and person 4 cannot be friends since person 0 and person 1 would be indirect friends (0--4--3--1).
 

Constraints:

2 <= n <= 1000
0 <= restrictions.length <= 1000
restrictions[i].length == 2
0 <= xi, yi <= n - 1
xi != yi
1 <= requests.length <= 1000
requests[j].length == 2
0 <= uj, vj <= n - 1
uj != vj
 

*/
// Solution
// C++ O(N + MN) O(N + M) DSU Math
class DSU {
private:
    std::vector<int> rank, parent;
    std::vector<std::vector<int>>* forbidden;
public:
    DSU(int n, std::vector<std::vector<int>>* f) {
        rank.resize(n);
        std::fill(rank.begin(), rank.end(), 1);
        for (int i = 0; i < n; ++i) {
            parent.push_back(i);
        }
        forbidden = f;
    }

    int find(int x) {
        while (x != parent[x]) {
            parent[x] = parent[parent[x]];
            x = parent[x];
        }
        return x;
    }

    bool union_(int x, int y) {
        int pX = find(x), pY = find(y);
        if (pX == pY) return true; // already friends
        // Check for restiction
        for (std::vector<int>& restriction : *forbidden) {
            int first = find(restriction[0]);
            int second = find(restriction[1]);
            if (first == pX && second == pY) return false;
            if (second == pX && first == pY) return false;
        }
        if (rank[pX] >= rank[pY]) {
            rank[pX] += rank[pY];
            parent[pY] = pX;
        } else {
            rank[pY] += rank[pX];
            parent[pX] = pY;
        }
        return true;
    }
};

class Solution {
public:
    vector<bool> friendRequests(int n, vector<vector<int>>& restrictions, vector<vector<int>>& requests) {
        DSU dsu = DSU(n, &restrictions);
        std::vector<bool> output;
        for (std::vector<int>& request : requests) {
            output.push_back(dsu.union_(request[0], request[1]));
        }
        return output;
    }
};

// Let's look at the constraints:
// 1 <= N <= 1000 which is help us to use O(N^2) operations here
// and 1 <= M <= 1000 which is mean, that we should validate each request
// for at most O(Nlog(N)) time
// Let's observe that when we deal with a request we should consider the all
// "u" network with all "v" network. It is related to "component" pattern
// That fact is allow us to use Disjoint-Set-Union structure
// And per each request let's traverse the restriction list and check wether the "requested"
// component contain those two current components or not. In the case if it is,
// we just decline that call or accept it
// The overall complexity is O(N + MN)
// The memory complexity is O(N + M)