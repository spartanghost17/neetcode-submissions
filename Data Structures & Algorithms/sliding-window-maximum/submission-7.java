class Solution {
    public int[] maxSlidingWindow(int[] nums, int k) {
        int n = nums.length;
        List<Integer> output = new ArrayList<>();
        Deque<Integer> dq = new ArrayDeque<>();
        int l = 0;
        for(int r = 0; r < nums.length; r++) {
            // add right
            // drop overshadowed candidates
            while(!dq.isEmpty() && nums[dq.peekLast()] <= nums[r]) 
                dq.pollLast();

            // add to window
            dq.addLast(r);

            if(r - l + 1 > k) {
                l += 1;

                //remove expired candidate
                if(dq.peekFirst() < l)
                    dq.pollFirst();
            }

            if(r - l + 1 == k) 
                output.add(nums[dq.peekFirst()]);
        }

        int[] res = new int[output.size()];
        for(int i = 0; i < output.size(); i++)
            res[i] = output.get(i);
        return res;
    }
}
