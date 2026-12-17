package checks

import (
	"context"
	"fmt"
	"time"

	"github.com/openbao/openbao/api/v2"
	"github.com/openbao/openbao/sdk/v2/helper/testcluster"
)

type KVv2IntegrityCheck struct{}

const (
	kvv2MountPath  = "kv"
	kvv2SecretPath = "a/key"
	kvv2Value      = "known-value"
)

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

	err = client.Sys().Mount(kvv2MountPath, &api.MountInput{
		Type: "kv",
		Options: map[string]string{
			"version": "2",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to mount kv: %w", err)
	}

	for {
		_, err = client.KVv2(kvv2MountPath).Put(ctx, kvv2SecretPath, map[string]any{
			"value": kvv2Value,
		})
		if err == nil || ctx.Err() != nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
		if ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("couldn't put value in kv: %w", err)
	}
	return nil
}

func (k *KVv2IntegrityCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	return nil
}

func (k *KVv2IntegrityCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	nodes := checkCtx.Cluster.ClusterNodes
	for i, node := range nodes {
		secret, err := node.APIClient().KVv2(kvv2MountPath).Get(ctx, kvv2SecretPath)
		for err != nil && ctx.Err() == nil {
			time.Sleep(500 * time.Millisecond)
			if ctx.Err() != nil {
				break
			}
			secret, err = node.APIClient().KVv2(kvv2MountPath).Get(ctx, kvv2SecretPath)
		}
		if err != nil {
			return fmt.Errorf("node %d (%s): error while trying to read kv: %w", i, node.Name(), err)
		}
		if secret == nil || secret.Data == nil {
			return fmt.Errorf("node %d (%s): kv secret is empty", i, node.Name())
		}
		if valueGot := secret.Data["value"]; valueGot != kvv2Value {
			return fmt.Errorf("node %d (%s): read value from kv is not the same: got = %v, want = %v", i, node.Name(), valueGot, kvv2Value)
		}
	}
	return nil
}
