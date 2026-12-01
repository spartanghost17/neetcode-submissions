"""
# Definition for a Node.
class Node:
    def __init__(self, x: int, next: 'Node' = None, random: 'Node' = None):
        self.val = int(x)
        self.next = next
        self.random = random
"""

class Solution:
    def copyRandomList(self, head: 'Optional[Node]') -> 'Optional[Node]':
        mapping: Dict[Node, Node] = {} # Space = O(n)
        old = head

        while old: # Time = O(n)
            mapping[old] = Node(x=old.val, next=None, random=None)
            old = old.next
        
        old = head

        while old:
            newNode: Node = mapping.get(old)
            newNode.next: Node = mapping.get(old.next, None)
            newNode.random: Node = mapping.get(old.random, None)

            old = old.next
        
        return mapping.get(head)