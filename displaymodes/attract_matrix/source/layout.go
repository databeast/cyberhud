package source

import "math/rand"

// ColumnRanks gives each of total columns its place in the order columns
// switch on as density rises: rank 0 is always on, and with density d the
// columns ranked below floor(total*d) are on. The order is a permutation
// seeded by total, so a panel always lights its columns in the same order.
func ColumnRanks(total int) []int {
	ranks := make([]int, max(total, 0))
	if total <= 0 {
		return ranks
	}
	perm := rand.New(rand.NewSource(int64(total))).Perm(total)
	for rank, col := range perm {
		ranks[col] = rank
	}
	return ranks
}
