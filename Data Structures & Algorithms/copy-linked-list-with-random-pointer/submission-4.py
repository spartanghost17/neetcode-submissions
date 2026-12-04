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
        copies: dict[Node, Node] = {}
        curr = head

        while curr:
            node = Node(x=curr.val)
            copies[curr] = node
            curr = curr.next
        
        curr = head

        while curr:
            copy = copies.get(curr) # get new node
            copy.next = copies.get(curr.next) # copy next
            copy.random = copies.get(curr.random)
            curr = curr.next

        return copies.get(head)


        