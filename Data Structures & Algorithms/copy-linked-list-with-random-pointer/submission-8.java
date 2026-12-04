/*
// Definition for a Node.
class Node {
    int val;
    Node next;
    Node random;

    public Node(int val) {
        this.val = val;
        this.next = null;
        this.random = null;
    }
}
*/

class Solution {
    public Node copyRandomList(Node head) {
        Map<Node, Node> mapping = new HashMap<>();
        Node curr = head;
        while(curr != null){
            mapping.put(curr, new Node(curr.val));
            curr = curr.next;
        }

        curr = head;
        while(curr != null){
            Node copyNode = mapping.get(curr);
            copyNode.next = mapping.get(curr.next);
            copyNode.random = mapping.get(curr.random);
            curr = curr.next;
        }

        return mapping.get(head);
    }
}
