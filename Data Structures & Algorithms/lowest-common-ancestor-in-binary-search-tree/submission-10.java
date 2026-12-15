/**
 * Definition for a binary tree node.
 * public class TreeNode {
 *     int val;
 *     TreeNode left;
 *     TreeNode right;
 *     TreeNode() {}
 *     TreeNode(int val) { this.val = val; }
 *     TreeNode(int val, TreeNode left, TreeNode right) {
 *         this.val = val;
 *         this.left = left;
 *         this.right = right;
 *     }
 * }
 */

class Solution {
    public TreeNode lowestCommonAncestor(TreeNode root, TreeNode p, TreeNode q) {
        while (root != null) {
            if (p.val < root.val && q.val < root.val)      root = root.left;
            else if (p.val > root.val && q.val > root.val) root = root.right;
            else return root;
        }
        return null;
    }
    // public TreeNode lowestCommonAncestor(TreeNode root, TreeNode p, TreeNode q) {
    //     Deque<TreeNode> pPath = new ArrayDeque<>();
    //     Deque<TreeNode> qPath = new ArrayDeque<>();
    //     TreeNode res = null;
    //     dfs(root, p, pPath);//t=O(n) s=O(h)=O(n)
    //     dfs(root, q, qPath);//t=O(m) s=O(h)=O(m)

    //     while(pPath.size() > qPath.size()) pPath.removeLast();
    //     while(qPath.size() > pPath.size()) qPath.removeLast();

    //     while(!pPath.isEmpty()) {
    //         if(pPath.peekLast() == qPath.peekLast()) {
    //             return pPath.getLast();
    //         }
    //         pPath.removeLast();
    //         qPath.removeLast();
    //     }

    //     return null;
    // }


    // public void dfs(TreeNode root, TreeNode target, Deque<TreeNode> path) {
    //     if(root == null) return;
        
    //     path.addLast(root);

    //     if(root == target) return;

    //     if(target.val < root.val) {
    //         dfs(root.left, target, path);
    //     } else {
    //         dfs(root.right, target, path);
    //     }
    // }
}
