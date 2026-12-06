/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
    var res *ListNode
	cur := head

	for cur != nil {
		tmp := &ListNode{
    		Val:  cur.Val,
    		Next: res,
		}
		res = tmp

		cur = cur.Next
	}

	return res
}
