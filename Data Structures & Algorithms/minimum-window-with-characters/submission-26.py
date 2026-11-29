class Solution:
    def minWindow(self, s: str, t: str) -> str:
        if len(t) > len(s):
            return ""
        
        have: dict = {}
        need: dict = {}
        bestLength: int = float("inf")
        bestL: int = 0
        bestR: int = 0
        l: int = 0

        for _, c in enumerate(t):
            need[c] = need.get(c, 0) + 1
        
        required: int = len(need)
        formed: int = 0

        for r, c in enumerate(s):
            have[c] = have.get(c, 0) + 1

            if c in need and have[c] == need[c]:
                formed += 1
            
            while formed == required:
                currL: int = r - l + 1
                if currL < bestLength:
                    bestLength = currL
                    bestL = l
                    bestR = r
                
                leftChar = s[l]
                have[leftChar] = have.get(leftChar, 0) - 1

                if leftChar in need and have[leftChar] < need[leftChar]:
                    formed -= 1

                l += 1
            
        if bestLength == float("inf"):
            return ""
        
        return s[bestL: bestR + 1]

