class Solution {
    public String minWindow(String s, String t) {
        if(t.length() > s.length()) return "";
        Map<Character, Integer> need = new HashMap<>();
        Map<Character, Integer> have = new HashMap<>();

        for(char c : t.toCharArray()) {
            need.put(c, need.getOrDefault(c, 0) + 1);
        }
        int required = need.size();
        int formed = 0;

        int bestLength = Integer.MAX_VALUE;
        int bestL = 0;
        int bestR = 0;
        int l = 0;



        for(int r = 0; r < s.length(); r++) {
            char c = s.charAt(r);
            have.put(c, have.getOrDefault(c, 0) + 1);

            if(need.containsKey(c) && have.get(c).equals(need.get(c))) formed++;

            // WHILE VALID:
            // min = min(min, window_size); remove left 012345
            while(formed == required) {
                int currL = r - l + 1;
                if(currL < bestLength) {
                    bestLength = currL;
                    bestL = l;
                    bestR = r;
                }

                char leftChar = s.charAt(l);
                //have.get(leftChar) - 1; have[lc] = have.get(lc, 0) - 1;
                have.put(leftChar, have.getOrDefault(leftChar, 0) - 1);
                // if(have.get(leftChar) == 0) {
                //     have.remove(leftChar);
                // }

                if(need.containsKey(leftChar) && have.get(leftChar) < need.get(leftChar)) formed--;

                l++;
            }
        }

        if(bestLength == Integer.MAX_VALUE) return "";        

        return s.substring(bestL, bestR + 1);
    }
}
