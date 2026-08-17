package shard_test
import ("fmt"; "testing"; "github.com/LYH2263/go-kv-shard/internal/shard")
func TestShardInRange(t *testing.T) {
	for i := 0; i < 500; i++ {
		key := fmt.Sprintf("key-%d", i)
		s := shard.ShardOf(key, 4)
		if s < 0 || s >= 4 { t.Fatalf("key=%s shard=%d", key, s) }
	}
}
