func twoSum(nums []int, target int) []int {
   mp := make(map[int]int) 
   for i, val := range nums{
	mp[val] = i+1
   }
   for i, n1 := range nums{
	if j := mp[target-n1]; (j != 0 && i!=(j-1)){
		return []int{i, j-1}
	}
   }
   return []int{}
}
