func minWindow(s string, t string) string {
	if  len(t) > len(s) {
		return ""
	}

	var need [128]int
	required := 0
	for i := 0; i < len(t); i++ {
		if need[t[i]] == 0 {
			required++
		}
		need[t[i]]++
	}

	var window [128]int
	formed := 0
	left := 0
	minLen := len(s) + 1
	bestStart := 0

	for right := 0; right < len(s); right++ {
		ch := s[right]
		window[ch]++

		if need[ch] > 0 && window[ch] == need[ch] {
			formed++
		}

		for formed == required {
			if right-left+1 < minLen {
				minLen = right - left + 1
				bestStart = left
			}

			leftCh := s[left]
			window[leftCh]--
			if need[leftCh] > 0 && window[leftCh] < need[leftCh] {
				formed--
			}
			left++
		}
	}

	if minLen > len(s) {
		return ""
	}

	return s[bestStart : bestStart+minLen]
}