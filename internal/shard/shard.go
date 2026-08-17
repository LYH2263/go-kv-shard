package shard
func ShardOf(key string, n int) int {
	var h uint64
	for i := 0; i < len(key); i++ { h = h*131 + uint64(key[i]) }
	return int(h % uint64(n))
}
