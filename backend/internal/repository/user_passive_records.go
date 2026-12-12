package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type userPassiveRecordCache struct{ client *redis.Client }

func NewUserPassiveRecordStore(client *redis.Client) service.UserPassiveRecordStore {
	return &userPassiveRecordCache{client}
}
func userPassiveRecordsKey(userID int64, kind string) string {
	return fmt.Sprintf("user_passive:{%d}:%s", userID, kind)
}

var appendUserPassive = redis.NewScript(`
local record = cjson.decode(ARGV[1])
if record.kind == 'ttft' then
  local streak = 0
  if record.event ~= '正常' then streak = redis.call('INCR', KEYS[2]) else redis.call('DEL', KEYS[2]) end
  if streak > 0 then redis.call('EXPIRE', KEYS[2], 1800) end
  record.breach_streak = streak
end
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', ARGV[3])
redis.call('ZADD', KEYS[1], ARGV[2], cjson.encode(record))
redis.call('ZREMRANGEBYRANK', KEYS[1], 0, -501)
redis.call('EXPIRE', KEYS[1], 604800)
return 1`)

func (r *userPassiveRecordCache) Append(ctx context.Context, uid, keyID int64, record service.UserPassiveRecord) error {
	if uid <= 0 || keyID <= 0 {
		return fmt.Errorf("invalid record owner")
	}
	record.ID = uuid.NewString()
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	key := userPassiveRecordsKey(uid, record.Kind)
	return appendUserPassive.Run(ctx, r.client, []string{key, fmt.Sprintf("user_passive:{%d}:streak:%d", uid, keyID)}, data, record.CreatedAt.UnixMilli(), time.Now().Add(-7*24*time.Hour).UnixMilli()).Err()
}
func (r *userPassiveRecordCache) List(ctx context.Context, uid int64, kind string, page, size int) (*service.UserPassiveRecords, error) {
	if uid <= 0 {
		return nil, fmt.Errorf("invalid record owner")
	}
	key := userPassiveRecordsKey(uid, kind)
	pipe := r.client.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(time.Now().Add(-7*24*time.Hour).UnixMilli(), 10))
	total := pipe.ZCard(ctx, key)
	items := pipe.ZRevRange(ctx, key, int64((page-1)*size), int64(page*size-1))
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}
	result := &service.UserPassiveRecords{Items: []service.UserPassiveRecord{}, Total: total.Val(), Page: page, PageSize: size}
	for _, raw := range items.Val() {
		var row service.UserPassiveRecord
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			return nil, err
		}
		result.Items = append(result.Items, row)
	}
	return result, nil
}
