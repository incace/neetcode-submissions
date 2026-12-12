/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    cnt := 0
	cur := head

	for cur != nil {
		cnt++
		cur = cur.Next
	}

	hit := cnt - n + 1
	cnt = 0
	cur = head
	var prev *ListNode

	for cur != nil {
		cnt++
		if hit == cnt {
			if prev != nil {
				prev.Next = cur.Next
				cur.Next = nil
			} else {
				return cur.Next
			}
		}
		prev = cur
		cur = cur.Next
	}
	return head
}
