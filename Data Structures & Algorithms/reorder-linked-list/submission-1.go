/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
    f, s := head, head

	for f != nil && f.Next != nil {
		f = f.Next.Next
		s = s.Next
	}

	var prev *ListNode
	curr := s.Next

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}
	s.Next = nil
	s = head
	f = prev

	for f != nil {
		tmp1 := s.Next
		tmp2 := f.Next
		s.Next = f
		f.Next = tmp1
		s = tmp1
		f = tmp2
	}


}
