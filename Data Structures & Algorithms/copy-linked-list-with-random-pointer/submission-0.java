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
        // Node dummy = new Node(0);
        // Node copy = dummy;
        Node old = head;
        Map<Node, Node> mapping = new HashMap<>();

        while(old != null) {
            Node newNode = new Node(old.val);
            mapping.put(old, newNode);
            old = old.next;
        }

        old = head;

        while(old != null) {
            Node newNode = mapping.get(old);
            newNode.next = mapping.getOrDefault(old.next, null);
            newNode.random = mapping.getOrDefault(old.random, null);
            
            // copy.next = newNode;
            // copy = copy.next;
            old = old.next;
        }

        //return dummy.next;
        return mapping.get(head);
    }
}
