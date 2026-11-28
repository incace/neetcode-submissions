func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
        return false
    }

    var s1cnt, s2cnt [26]int

	for i:= 0; i < len(s1); i++ {
		s1cnt[s1[i] - 'a']++
		s2cnt[s2[i] - 'a']++
	}
	if s1cnt == s2cnt{
		return true
	}
	
	for i := len(s1); i < len(s2); i++ {
		s2cnt[s2[i - len(s1)] - 'a']--
		s2cnt[s2[i] - 'a']++
		if s1cnt == s2cnt{
			return true
		}
	}

	return false
}
