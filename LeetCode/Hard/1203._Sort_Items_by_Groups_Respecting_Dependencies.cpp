/*
There are n items each belonging to zero or one of m groups where group[i] is the group that the i-th item belongs to and it's equal to -1 if the i-th item belongs to no group. The items and the groups are zero indexed. A group can have no item belonging to it.

Return a sorted list of the items such that:

The items that belong to the same group are next to each other in the sorted list.
There are some relations between these items where beforeItems[i] is a list containing all the items that should come before the i-th item in the sorted array (to the left of the i-th item).
Return any solution if there is more than one solution and return an empty list if there is no solution.

 

Example 1:



Input: n = 8, m = 2, group = [-1,-1,1,0,0,1,0,-1], beforeItems = [[],[6],[5],[6],[3,6],[],[],[]]
Output: [6,3,4,1,5,2,0,7]
Example 2:

Input: n = 8, m = 2, group = [-1,-1,1,0,0,1,0,-1], beforeItems = [[],[6],[5],[6],[3],[],[4],[]]
Output: []
Explanation: This is the same as example 1 except that 4 needs to be before 6 in the sorted list.
 

Constraints:

1 <= m <= n <= 3 * 104
group.length == beforeItems.length == n
-1 <= group[i] <= m - 1
0 <= beforeItems[i].length <= n - 1
0 <= beforeItems[i][j] <= n - 1
i != beforeItems[i][j]
beforeItems[i] does not contain duplicates elements.
 

*/
// Solution
// C++ O(N + M + E) O(N + M + E) GraphTheory KahnAlgorithm
class Solution {
public:
    vector<int> sortItems(int n, int m, vector<int>& group, vector<vector<int>>& beforeItems) {
        for (int i = 0; i < n; ++i) {
            if (group[i] == -1) group[i] = m++;
        }
        std::vector<std::vector<int>> groupComponent(m);
        for (int i = 0; i < n; ++i) groupComponent[group[i]].push_back(i);

        std::vector<int> inDegreeGroup(m, 0), inDegreeVertex(n, 0);
        std::vector<std::vector<int>> depGroupToGroup(m), vertexToVertex(n);

        for (int v = 0; v < n; ++v) {
            for (int d : beforeItems[v]) {
                if (group[d] == group[v]) {
                    ++inDegreeVertex[v];
                    vertexToVertex[d].push_back(v);
                } else {
                    ++inDegreeGroup[group[v]];
                    depGroupToGroup[group[d]].push_back(group[v]);
                }
            }
        }

        std::vector<int> curGroups;
        for (int g = 0; g < m; ++g)
            if (!inDegreeGroup[g]) curGroups.push_back(g);

        std::vector<int> output;
        output.reserve(n);
        while (!curGroups.empty()) {
            int curGroup = curGroups.back(); curGroups.pop_back();
            std::vector<int> curNodes;
            for (int i : groupComponent[curGroup]) {
                if (!inDegreeVertex[i]) curNodes.push_back(i);
            }
            size_t before = output.size();
            while (!curNodes.empty()) {
                int node = curNodes.back(); curNodes.pop_back();
                output.push_back(node);
                for (int dependedVertex : vertexToVertex[node]) {
                    if (--inDegreeVertex[dependedVertex] == 0) curNodes.push_back(dependedVertex);
                }
            }
            if (output.size() - before != groupComponent[curGroup].size()) return {};                              

            for (int dependedGroup : depGroupToGroup[curGroup]) {
                if (--inDegreeGroup[dependedGroup] == 0) curGroups.push_back(dependedGroup);
            }
        }
        return (output.size() == (size_t)n ? output : std::vector<int>{});
    }
};