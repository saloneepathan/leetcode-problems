
from collections import defaultdict, deque

class Solution:
    def validArrangement(self, pairs):
        adjacencyMatrix = defaultdict(deque)
        inDegree = defaultdict(int)
        outDegree = defaultdict(int)

        # Build adjacency list and calculate degrees
        for start, end in pairs:
            adjacencyMatrix[start].append(end)
            outDegree[start] += 1
            inDegree[end] += 1

        result = []

        # Hierholzer's algorithm (DFS)
        def visit(node):
            while adjacencyMatrix[node]:
                nextNode = adjacencyMatrix[node].popleft()
                visit(nextNode)

            result.append(node)

        # Find the starting node
        startNode = pairs[0][0]

        for node in outDegree:
            if outDegree[node] == inDegree[node] + 1:
                startNode = node
                break

        # Perform DFS
        visit(startNode)

        # Reverse the traversal result
        result.reverse()

        # Construct the valid arrangement
        pairedResult = [
            [result[i - 1], result[i]]
            for i in range(1, len(result))
        ]

        return pairedResult


# Driver code
if __name__ == "__main__":
    solution = Solution()

    pairs = [[5, 1], [4, 5], [11, 9], [9, 4]]

    answer = solution.validArrangement(pairs)

    print("Valid Arrangement:")
    for pair in answer:
        print(pair)
