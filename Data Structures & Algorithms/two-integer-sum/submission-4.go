func twoSum(nums []int, target int) []int {
   mp := make(map[int]int) 
   for i, val := range nums{
	if j := mp[target-val]; (j != 0 && i!=(j-1)){
		return []int{j-1, i}
	}
	mp[val] = i+1
   }
   return []int{}
}
