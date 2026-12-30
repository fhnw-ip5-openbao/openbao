package checks

import (
	"context"
	"fmt"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster"
)

type KVv2IntegrityCheck struct{}

func NewKVv2IntegrityCheck() Check {
	return &KVv2IntegrityCheck{}
}

func (k *KVv2IntegrityCheck) Name() CheckName {
	return KVv2Integrity
}

func (k *KVv2IntegrityCheck) Before(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes

	activeIdx, err := testcluster.WaitForActiveNode(ctx, checkCtx.Cluster)
	if err != nil {
		return fmt.Errorf("failed waiting for active node: %w", err)
	}

	client := nodes[activeIdx].APIClient()
	return setupKVv2(ctx, client, kvv2MountPath, kvv2SecretPath, kvv2Value)
}

func (k *KVv2IntegrityCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	return nil
}

func (k *KVv2IntegrityCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes
	for i, node := range nodes {
		if err := verifyKVv2(ctx, node.APIClient(), kvv2MountPath, kvv2SecretPath, kvv2Value); err != nil {
			return fmt.Errorf("node %d (%s): %w", i, node.Name(), err)
		}
	}
	return nil
}
