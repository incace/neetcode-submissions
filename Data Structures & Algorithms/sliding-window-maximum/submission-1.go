type MaxHeap [][2]int

func (h MaxHeap) Len() int            { return len(h) }
func (h MaxHeap) Less(i, j int) bool  { return h[i][0] > h[j][0] }
func (h MaxHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MaxHeap) Push(x interface{}) { *h = append(*h, x.([2]int)) }
func (h *MaxHeap) Pop() interface{} {
   old := *h
   n := len(old)
   x := old[n-1]
   *h = old[:n-1]
   return x
}

func maxSlidingWindow(nums []int, k int) []int {
	maxHeap := &MaxHeap{}
   	heap.Init(maxHeap)

	res := make([]int, 0)

	for i := 0; i < len(nums); i++ {
       heap.Push(maxHeap, [2]int{nums[i], i})
       if i >= k - 1 {
           for (*maxHeap)[0][1] <= i - k {
               heap.Pop(maxHeap)
           }
           res = append(res, (*maxHeap)[0][0])
       }
   	}
	return res

}
