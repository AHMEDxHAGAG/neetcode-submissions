import "slices"
func groupAnagrams(strs []string) [][]string {
	mp := make(map[string][]string)
	for _, val := range strs{
		s := []rune(val)
		slices.Sort(s)
		mp[string(s)] = append(mp[string(s)], val)
	}
	res := [][]string{}
	for _, val := range mp{
		row := []string{}
		for _, elem := range val{
			row = append(row, elem)
		}
		res = append(res, row)	
	}
	return res
}
