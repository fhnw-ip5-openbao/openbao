package checks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster"
)

type HealthCheck struct{}

func NewHealthCheck() Check {
	return &HealthCheck{}
}

func (h *HealthCheck) Name() CheckName {
	return Health
}

func (h *HealthCheck) Before(ctx context.Context, checkCtx *CheckContext) error {
	return h.verifyHealth(ctx, checkCtx)
}

func (h *HealthCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	return h.verifyHealth(ctx, checkCtx)
}

func (h *HealthCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	return h.verifyHealth(ctx, checkCtx)
}

// verifyHealth checks that all nodes are reachable, unsealed and that the cluster agrees on one active leader
func (h *HealthCheck) verifyHealth(ctx context.Context, checkCtx *CheckContext) error {
	if checkCtx == nil || checkCtx.Cluster == nil {
		return errors.New("check context or cluster is nil")
	}

	nodes := checkCtx.Cluster.ClusterNodes
	if len(nodes) == 0 {
		return errors.New("cluster has no nodes")
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	for i := range nodes {
		if err := testcluster.NodeHealthy(ctx, checkCtx.Cluster, i); err != nil {
			return fmt.Errorf("node %d (%s) unhealthy: %w", i, nodes[i].Name(), err)
		}
	}

	// retry if leader election hasn't finished
	lastErr := h.checkLeader(ctx, checkCtx)
	for lastErr != nil && ctx.Err() == nil {
		time.Sleep(500 * time.Millisecond)
		if ctx.Err() != nil {
			break
		}
		lastErr = h.checkLeader(ctx, checkCtx)
	}
	return lastErr
}

// checkLeader verifies via /sys/health & /sys/leader a single consistent active leader on every node
func (h *HealthCheck) checkLeader(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes
	leaderAddress := ""
	leaderCount := 0
	for i := range nodes {
		client := nodes[i].APIClient()
		reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		health, err := client.Sys().HealthWithContext(reqCtx)
		if err != nil {
			cancel()
			return fmt.Errorf("node %d (%s) health: %w", i, nodes[i].Name(), err)
		}

		if health == nil || !health.Initialized {
			cancel()
			return fmt.Errorf("node %d (%s) health is nil or not initialized", i, nodes[i].Name())
		}

		// check all unsealed
		if health.Sealed {
			cancel()
			return fmt.Errorf("node %d (%s) not unsealed", i, nodes[i].Name())
		}

		leader, err := client.Sys().LeaderWithContext(reqCtx)
		cancel()
		if err != nil {
			return fmt.Errorf("node %d (%s) leader: %w", i, nodes[i].Name(), err)
		}

		if leader == nil {
			return fmt.Errorf("node %d (%s) leader is nil", i, nodes[i].Name())
		}

		// if not HA theres no leader, check that the single node isn't standby
		if len(nodes) == 1 && !leader.HAEnabled {
			if !health.Standby {
				return nil
			}
			return fmt.Errorf("node %d (%s) is not HA and standby", i, nodes[i].Name())
		}

		if !leader.HAEnabled {
			return fmt.Errorf("node %d (%s) reports HA disabled in %d-node cluster", i, nodes[i].Name(), len(nodes))
		}

		if leader.LeaderAddress == "" {
			return fmt.Errorf("node %d (%s) has no leaderAddress", i, nodes[i].Name())
		}

		// all same leader ip
		if leaderAddress == "" {
			leaderAddress = leader.LeaderAddress
		} else if leaderAddress != leader.LeaderAddress {
			return fmt.Errorf("node %d (%s) has different leaderAddress: got = %q, want = %q", i, nodes[i].Name(), leader.LeaderAddress, leaderAddress)
		}
		// is_self === !standby
		if leader.IsSelf {
			if health.Standby {
				return fmt.Errorf("node %d (%s) leader.IsSelf and health.Standby true", i, nodes[i].Name())
			}
			leaderCount++
		} else {
			if !health.Standby {
				return fmt.Errorf("node %d (%s) must be health.Standby true", i, nodes[i].Name())
			}
		}
	}
	if leaderCount != 1 {
		return fmt.Errorf("expected leaderCount to be 1, actual leaderCount is: %d", leaderCount)
	}
	return nil
}
