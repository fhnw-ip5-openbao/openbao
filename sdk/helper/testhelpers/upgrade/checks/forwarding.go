package checks

import (
	"context"
	"fmt"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster"
)

const fwdMountPath = "fwd-kv"

// forwardingCheck checks that HA req forwarding still works during rolling upgrade.
// it mounts a kvv2 secret engine before the upgrade and writes a node tagged value on a standby node,
// then it reads it back from the active leader after each node restarts.
type forwardingCheck struct{}

func NewForwardingCheck() Check {
	return &forwardingCheck{}
}

func (f forwardingCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	return nil
}

func (f forwardingCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes
	if len(nodes) < 2 {
		return nil
	}
	activeIdx, err := testcluster.WaitForActiveNode(ctx, checkCtx.Cluster)
	if err != nil {
		return fmt.Errorf("failed waiting for activenode: %w", err)
	}
	standbyIdx := -1
	for i := range nodes {
		if i != activeIdx {
			standbyIdx = i
			break
		}
	}
	if standbyIdx == -1 {
		return nil
	}
	want := fmt.Sprintf("value from node-%d", standbyIdx)
	if _, err := nodes[standbyIdx].APIClient().KVv2("fwd-kv").Put(ctx, kvv2SecretPath, map[string]any{
		"value": want,
	}); err != nil {
		return err
	}
	return verifyKVv2(ctx, nodes[activeIdx].APIClient(), fwdMountPath, kvv2SecretPath, want)
}

func (f forwardingCheck) Before(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes
	if len(nodes) < 2 {
		return nil
	}
	activeIdx, err := testcluster.WaitForActiveNode(ctx, checkCtx.Cluster)
	if err != nil {
		return fmt.Errorf("failed waiting for activenode: %w", err)
	}
	client := nodes[activeIdx].APIClient()
	return setupKVv2(ctx, client, fwdMountPath, kvv2SecretPath, kvv2Value)
}

func (f forwardingCheck) Name() CheckName {
	return MixedVersionForwarding
}

var _ Check = forwardingCheck{}
