/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	carry := 0
	res := &ListNode{
		Val:  0,
		Next: nil,
	}
	cur := res
	c1 := l1
	c2 := l2

	for c1 != nil && c2 != nil {
		c1 = c1.Next
		c2 = c2.Next
	}

	if c1 == nil {
		c1 = l1
		c2 = l2
	} else {
		c1 = l2
		c2 = l1
	}

	for c1 != nil {
		sum := c1.Val + c2.Val + carry
		tmp := &ListNode{
			Val:  sum % 10,
			Next: nil,
		}
		carry = sum / 10
		cur.Next = tmp
		cur = cur.Next

		c1 = c1.Next
		c2 = c2.Next
	}

	for c2 != nil {
		sum := c2.Val + carry
		tmp := &ListNode{
			Val:  sum % 10,
			Next: nil,
		}
		carry = sum / 10
		cur.Next = tmp
		cur = cur.Next

		c2 = c2.Next
	}

	if carry > 0 {
		cur.Next = &ListNode{
			Val:  carry,
			Next: nil,
		}
	}

	return res.Next
}