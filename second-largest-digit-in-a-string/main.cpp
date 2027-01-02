
#include <iostream>
#include <string>
#include <cctype>
using namespace std;

class Solution {
public:
    int secondHighest(string s) {
        int largest = -1;
        int secondLargest = -1;

        for (char ch : s) {
            if (isdigit(ch)) {
                int digit = ch - '0';

                if (digit > largest) {
                    secondLargest = largest;
                    largest = digit;
                }
                else if (digit < largest && digit > secondLargest) {
                    secondLargest = digit;
                }
            }
        }

        return secondLargest;
    }
};

int main() {
    Solution solution;

    string s;
    cin >> s;

    cout << solution.secondHighest(s) << endl;

    return 0;
}
