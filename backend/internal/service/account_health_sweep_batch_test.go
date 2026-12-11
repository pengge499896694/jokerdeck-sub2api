package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// batchTestGroups 只提供分组查询，不触网。
type batchTestGroups struct {
	GroupRepository
	groups []Group
}

func (g *batchTestGroups) ListActive(context.Context) ([]Group, error) { return g.groups, nil }

func (g *batchTestGroups) GetByID(_ context.Context, id int64) (*Group, error) {
	for i := range g.groups {
		if g.groups[i].ID == id {
			return &g.groups[i], nil
		}
	}
	return nil, nil
}

func newBatchRunner(groups ...Group) *HealthSweepBatchRunner {
	return NewHealthSweepBatchRunner(nil, nil, &batchTestGroups{groups: groups})
}

// 组名必须来自真实分组，账单页才能显示可读名称。
func TestHealthSweepBatchResolvesNames(t *testing.T) {
	runner := newBatchRunner(Group{ID: 1, Name: "a"}, Group{ID: 2, Name: "b"})
	ids, names, err := runner.resolveGroups(context.Background(), []int64{2, 1, 2})
	require.NoError(t, err)
	require.Equal(t, []int64{2, 1}, ids, "去重并保留顺序")
	require.Equal(t, "a", names[1])
	require.Equal(t, "b", names[2])
}

// 不传分组表示"全部启用分组"，这是超管一键全站巡检的入口。
func TestHealthSweepBatchDefaultsToAllActiveGroups(t *testing.T) {
	runner := newBatchRunner(Group{ID: 5, Name: "x"}, Group{ID: 6, Name: "y"})
	ids, names, err := runner.resolveGroups(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, ids, 2)
	require.Equal(t, "x", names[5])
}

// 不存在的分组必须拒绝，不能静默跳过——否则管理员会以为巡检过了。
func TestHealthSweepBatchRejectsUnknownGroup(t *testing.T) {
	runner := newBatchRunner(Group{ID: 1, Name: "a"})
	_, _, err := runner.resolveGroups(context.Background(), []int64{1, 999})
	require.Error(t, err)
}

// 超过上限要拒绝，避免一次勾选把全站拉满。
func TestHealthSweepBatchLimitsGroupCount(t *testing.T) {
	groups := make([]Group, 0, HealthSweepBatchMaxGroups+1)
	ids := make([]int64, 0, HealthSweepBatchMaxGroups+1)
	for i := 0; i < HealthSweepBatchMaxGroups+1; i++ {
		id := int64(i + 1)
		groups = append(groups, Group{ID: id, Name: "g"})
		ids = append(ids, id)
	}
	runner := newBatchRunner(groups...)
	_, _, err := runner.resolveGroups(context.Background(), ids)
	require.Error(t, err)
}

// 无分组可巡检时必须报错，不能创建一个空批次。
func TestHealthSweepBatchRejectsEmptySelection(t *testing.T) {
	runner := newBatchRunner()
	_, _, err := runner.resolveGroups(context.Background(), []int64{})
	require.Error(t, err)
}

// 预算累计是账单的正确性来源：多次探测必须相加。
func TestHealthSweepBatchAccumulatesCost(t *testing.T) {
	runner := NewHealthSweepBatchRunner(nil, nil, nil)

	runner.AddCost("b1", 0.001, 1)
	runner.AddCost("b1", 0.002, 1)
	runner.AddCost("b2", 0.5, 3)

	cost, requests := runner.spentWithRequests("b1")
	require.InDelta(t, 0.003, cost, 1e-12)
	require.EqualValues(t, 2, requests)

	cost2, requests2 := runner.spentWithRequests("b2")
	require.InDelta(t, 0.5, cost2, 1e-12)
	require.EqualValues(t, 3, requests2)
}

// 空白批次 ID 不得污染统计（单分组巡检没有批次）。
func TestHealthSweepBatchIgnoresEmptyBatchID(t *testing.T) {
	runner := NewHealthSweepBatchRunner(nil, nil, nil)
	runner.AddCost("", 1, 1)
	require.Zero(t, runner.spent(""))
	require.Empty(t, runner.costs)
}

// 非法的发起方必须拒绝：admin 与 user 的结算路径完全不同。
func TestHealthSweepBatchRejectsInvalidInitiator(t *testing.T) {
	runner := newBatchRunner(Group{ID: 1, Name: "a"})
	sweep := NewAccountHealthSweepService(nil, nil, nil, nil)
	runner.sweep = sweep

	_, err := runner.StartBatch(context.Background(), CreateHealthSweepBatchInput{Initiator: "root"})
	require.Error(t, err)
}

// 未装配 sweep 服务时不能假装成功。
func TestHealthSweepBatchRequiresSweepService(t *testing.T) {
	runner := NewHealthSweepBatchRunner(nil, nil, nil)
	_, err := runner.StartBatch(context.Background(), CreateHealthSweepBatchInput{})
	require.Error(t, err)
}
