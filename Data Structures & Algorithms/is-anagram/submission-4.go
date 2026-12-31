func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}
	ch := [26]byte{}
	for _, v := range s{
		ch[v-'a']++
	}
	for _, v := range t{
		ch[v-'a']--
	}
	for _, v := range ch{
		if v != 0{
			return false
		}
	}
	return true
}
