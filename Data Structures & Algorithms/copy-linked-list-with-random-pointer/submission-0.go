/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

 type Exchange struct {
	Rand_ind int
	Cur_real *Node
 }

func copyRandomList(head *Node) *Node {
    ind := 0
	cur := head
	dn := &Node{
		Val: 0,
		Next: nil,
		Random: nil,
	}

	addr_map := make(map[*Node]int)
	excange_map := make(map[int]*Exchange)

	for cur != nil {
		addr_map[cur] = ind
		ind++
		cur = cur.Next
	}

	ind = 0
	cur = head
	cur_new := dn

	for cur != nil {
		tmp_node := &Node{
			Val:    cur.Val,
			Next:   nil,
			Random: nil,
		}
		rand_ind := -1
		if cur.Random != nil {
			rand_ind = addr_map[cur.Random]
		}
		tmp_exs := &Exchange{
			Rand_ind: rand_ind,
			Cur_real: tmp_node,
		}
		cur_new.Next = tmp_node
		cur_new = tmp_node
		excange_map[ind] = tmp_exs
		ind++
		cur = cur.Next
	}


	ind = 0
	cur = dn.Next

	for cur != nil {
		tmp := excange_map[ind]
		if tmp.Rand_ind != -1 {
			cur.Random = excange_map[tmp.Rand_ind].Cur_real
		}
		cur = cur.Next
		ind++
	}

	return dn.Next

}
