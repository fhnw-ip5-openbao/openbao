package checks

import (
	"context"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster/docker"
)

type Name string

const (
	Health                 Name = "health"
	KVv2Integrity          Name = "kv_v2_integrity"
	Namespace              Name = "namespace"
	RecoveryKeyRotation    Name = "recovery_key_rotation"
	MixedVersionForwarding Name = "mixed_version_forwarding"
	AutoUnsealRestart      Name = "auto_unseal_restart"
)

type CheckContext struct {
	Cluster *docker.DockerCluster
}

type Check interface {
	Name() Name
	Before(ctx context.Context, checkCtx *CheckContext) error
	AfterNode(ctx context.Context, checkCtx *CheckContext) error
	After(ctx context.Context, checkCtx *CheckContext) error
}
