func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	res := &ListNode{}
	cur := res
	c1 := list1
	c2 := list2

	for c1 != nil {
		tmpval := 0
		if c2 == nil {
			break
		}

		if c2.Val >= c1.Val {
			tmpval = c1.Val
			c1 = c1.Next
		} else {
			tmpval = c2.Val
			c2 = c2.Next
		}

		tmp := &ListNode{
			Val:  tmpval,
			Next: nil,
		}
		cur.Next = tmp

		cur = cur.Next
	}

	for c1 != nil {
		tmp := &ListNode{
			Val:  c1.Val,
			Next: nil,
		}
		cur.Next = tmp
		cur = cur.Next
		c1 = c1.Next
	}

	for c2 != nil {
		tmp := &ListNode{
			Val:  c2.Val,
			Next: nil,
		}
		cur.Next = tmp
		cur = cur.Next
		c2 = c2.Next
	}

	return res.Next
}