//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupAutoSwitchRule(t *testing.T) {
	target := int64(42)
	self := int64(7)
	zero := int64(0)

	tests := []struct {
		name      string
		group     *Group
		wantOK    bool
		wantAfter int
		wantID    int64
		wantModel string
	}{
		{name: "nil group", group: nil},
		{name: "disabled", group: &Group{ID: self, AutoSwitchEnabled: false, AutoSwitchAfterRequests: 5, AutoSwitchTargetGroupID: &target}},
		{name: "missing target", group: &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: 5}},
		{name: "zero threshold", group: &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: 0, AutoSwitchTargetGroupID: &target}},
		{name: "negative threshold", group: &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: -1, AutoSwitchTargetGroupID: &target}},
		{name: "zero target", group: &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: 5, AutoSwitchTargetGroupID: &zero}},
		{name: "self target", group: &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: 5, AutoSwitchTargetGroupID: &self}},
		{
			name:      "valid",
			group:     &Group{ID: self, AutoSwitchEnabled: true, AutoSwitchAfterRequests: 5, AutoSwitchTargetGroupID: &target},
			wantOK:    true,
			wantAfter: 5,
			wantID:    target,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, model, after, ok := tt.group.AutoSwitchRule()
			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.wantAfter, after)
			require.Equal(t, tt.wantID, id)
			require.Equal(t, tt.wantModel, model)
		})
	}
}

// autoSwitchRepoStub 在 authRepoStub 的基础上实现可选的自动切换仓储能力。
type autoSwitchRepoStub struct {
	authRepoStub
	count           int
	incrementErr    error
	switched        bool
	switchCalls     int
	lastFromGroup   int64
	lastToGroup     int64
	lastTargetModel string
}

func (s *autoSwitchRepoStub) IncrementGroupSwitchCount(_ context.Context, _, _ int64) (int, error) {
	if s.incrementErr != nil {
		return 0, s.incrementErr
	}
	return s.count, nil
}

func (s *autoSwitchRepoStub) SwitchAPIKeyGroup(_ context.Context, _, fromGroupID, toGroupID int64, _ int, targetModel string) (bool, error) {
	s.switchCalls++
	s.lastFromGroup = fromGroupID
	s.lastToGroup = toGroupID
	s.lastTargetModel = targetModel
	return s.switched, nil
}

// autoSwitchUserRepoStub 在通用用户桩上记录"自动补授权"的调用。
type autoSwitchUserRepoStub struct {
	userRepoStub
	granted []int64
}

func (s *autoSwitchUserRepoStub) AddGroupToAllowedGroups(_ context.Context, _ int64, groupID int64) error {
	s.granted = append(s.granted, groupID)
	return nil
}

func newAutoSwitchTestKey(target int64, after int) *APIKey {
	groupID := int64(7)
	return &APIKey{
		ID:      100,
		UserID:  9,
		Key:     "sk-test",
		GroupID: &groupID,
		Group: &Group{
			ID:                      groupID,
			AutoSwitchEnabled:       true,
			AutoSwitchAfterRequests: after,
			AutoSwitchTargetGroupID: &target,
		},
	}
}

func TestRecordGroupAutoSwitch_SkipsBeforeThreshold(t *testing.T) {
	repo := &autoSwitchRepoStub{count: 3}
	users := &autoSwitchUserRepoStub{}
	svc := &APIKeyService{apiKeyRepo: repo, userRepo: users}

	svc.RecordGroupAutoSwitch(context.Background(), newAutoSwitchTestKey(42, 5))

	require.Zero(t, repo.switchCalls)
	require.Empty(t, users.granted)
}

func TestRecordGroupAutoSwitch_SwitchesAndGrantsTargetGroup(t *testing.T) {
	repo := &autoSwitchRepoStub{count: 5, switched: true}
	users := &autoSwitchUserRepoStub{}
	svc := &APIKeyService{apiKeyRepo: repo, userRepo: users}

	svc.RecordGroupAutoSwitch(context.Background(), newAutoSwitchTestKey(42, 5))

	require.Equal(t, 1, repo.switchCalls)
	require.EqualValues(t, 7, repo.lastFromGroup)
	require.EqualValues(t, 42, repo.lastToGroup)
	require.Equal(t, []int64{42}, users.granted)
}

func TestRecordGroupAutoSwitch_NoGrantWhenSwitchLost(t *testing.T) {
	repo := &autoSwitchRepoStub{count: 5, switched: false}
	users := &autoSwitchUserRepoStub{}
	svc := &APIKeyService{apiKeyRepo: repo, userRepo: users}

	svc.RecordGroupAutoSwitch(context.Background(), newAutoSwitchTestKey(42, 5))

	require.Equal(t, 1, repo.switchCalls)
	require.Empty(t, users.granted, "并发下未真正完成切换时不应补授权")
}

func TestRecordGroupAutoSwitch_IgnoresGroupWithoutRule(t *testing.T) {
	repo := &autoSwitchRepoStub{count: 99, switched: true}
	svc := &APIKeyService{apiKeyRepo: repo}
	key := newAutoSwitchTestKey(42, 5)
	key.Group.AutoSwitchEnabled = false

	svc.RecordGroupAutoSwitch(context.Background(), key)

	require.Zero(t, repo.switchCalls)
}

func TestRecordGroupAutoSwitch_PassesTargetModel(t *testing.T) {

	repo := &autoSwitchRepoStub{count: 5, switched: true}

	users := &autoSwitchUserRepoStub{}

	svc := &APIKeyService{apiKeyRepo: repo, userRepo: users}

	key := newAutoSwitchTestKey(42, 5)

	key.Group.AutoSwitchTargetModel = "deepseek-v4-pro"

	svc.RecordGroupAutoSwitch(context.Background(), key)

	require.Equal(t, 1, repo.switchCalls)

	require.EqualValues(t, 7, repo.lastFromGroup)

	require.EqualValues(t, 42, repo.lastToGroup)

	require.Equal(t, "deepseek-v4-pro", repo.lastTargetModel)

	require.Equal(t, []int64{42}, users.granted)
}

func TestRecordGroupAutoSwitch_EmptyTargetModel(t *testing.T) {

	repo := &autoSwitchRepoStub{count: 5, switched: true}

	users := &autoSwitchUserRepoStub{}

	svc := &APIKeyService{apiKeyRepo: repo, userRepo: users}

	svc.RecordGroupAutoSwitch(context.Background(), newAutoSwitchTestKey(42, 5))

	require.Equal(t, 1, repo.switchCalls)

	require.Empty(t, repo.lastTargetModel)
}
