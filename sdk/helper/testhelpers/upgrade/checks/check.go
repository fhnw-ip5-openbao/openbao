package checks

import (
	"context"
	"errors"
	"fmt"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster/docker"
)

type CheckName string

const (
	Health                 CheckName = "health"
	KVv2Integrity          CheckName = "kv_v2_integrity"
	Namespace              CheckName = "namespace"
	RecoveryKeyRotation    CheckName = "recovery_key_rotation"
	MixedVersionForwarding CheckName = "mixed_version_forwarding"
	AutoUnsealRestart      CheckName = "auto_unseal_restart"
)

type CheckContext struct {
	Cluster *docker.DockerCluster
}

type Check interface {
	Name() CheckName
	Before(ctx context.Context, checkCtx *CheckContext) error
	AfterNode(ctx context.Context, checkCtx *CheckContext) error
	After(ctx context.Context, checkCtx *CheckContext) error
}

func FromCheckName(checkName CheckName) (Check, error) {
	switch checkName {
	case Health:
		return NewHealthCheck(), nil
	case KVv2Integrity:
		return NewKVv2IntegrityCheck(), nil
	case Namespace:
		return NewNamespaceCheck(), nil
	case MixedVersionForwarding:
		return NewForwardingCheck(), nil
	case RecoveryKeyRotation, AutoUnsealRestart:
		return nil, fmt.Errorf("check %q not implemented yet", string(checkName))
	default:
		return nil, fmt.Errorf("unknown check: %s", string(checkName))
	}
}

func FromCheckNames(checkNames []string) ([]Check, error) {
	checks := make([]Check, 0, len(checkNames))
	var errs []error
	for _, name := range checkNames {
		check, err := FromCheckName(CheckName(name))
		if err != nil {
			errs = append(errs, err)
		} else {
			checks = append(checks, check)
		}
	}
	return checks, errors.Join(errs...)
}
