package checks

import (
	"context"
	"fmt"
	"time"

	"github.com/openbao/openbao/sdk/v2/helper/testcluster"
)

type namespaceCheck struct{}

const namespaceName = "testns"

func NewNamespaceCheck() Check {
	return &namespaceCheck{}
}

func (n namespaceCheck) Name() CheckName {
	return Namespace
}

func (n namespaceCheck) Before(ctx context.Context, checkCtx *CheckContext) error {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
	}

	nodes := checkCtx.Cluster.ClusterNodes
	activeIdx, err := testcluster.WaitForActiveNode(ctx, checkCtx.Cluster)
	if err != nil {
		return fmt.Errorf("failed waiting for active node: %w", err)
	}

	client := nodes[activeIdx].APIClient()
	_, err = client.Sys().CreateNamespaceWithContext(ctx, namespaceName, nil)
	if err != nil {
		return fmt.Errorf("failed to created namespace: %w", err)
	}

	nsClient := client.WithNamespace(namespaceName)
	return setupKVv2(ctx, nsClient, kvv2MountPath, kvv2SecretPath, kvv2Value)
}

func (n namespaceCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	return nil
}

func (n namespaceCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
	}

	nodes := checkCtx.Cluster.ClusterNodes
	activeIdx, err := testcluster.WaitForActiveNode(ctx, checkCtx.Cluster)
	if err != nil {
		return fmt.Errorf("failed waiting for active node: %w", err)
	}
	client := nodes[activeIdx].APIClient()
	nsOutput, err := client.Sys().ReadNamespaceWithContext(ctx, namespaceName)

	if err != nil {
		return fmt.Errorf("Couldn't read namespace (%q): %w", namespaceName, err)
	}
	if nsOutput == nil {
		return fmt.Errorf("namespace %q is missing after upgrade", namespaceName)
	}
	if nsOutput.Tainted == true {
		return fmt.Errorf("namespace %q is tainted", namespaceName)
	}
	if err := verifyKVv2(ctx, client.WithNamespace(namespaceName), kvv2MountPath, kvv2SecretPath, kvv2Value); err != nil {
		return fmt.Errorf("namespace %q: %w", namespaceName, err)
	}

	// delete namespace and check that its gone
	if _, err := client.Sys().DeleteNamespaceWithContext(ctx, namespaceName); err != nil {
		return fmt.Errorf("failed to delete namespace %q: %w", namespaceName, err)
	}

	for ctx.Err() == nil {
		nsOutput, err = client.Sys().ReadNamespaceWithContext(ctx, namespaceName)
		if err == nil && nsOutput == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("namespace %q was not deleted in time (last error: %v)", namespaceName, err)
}

var _ Check = namespaceCheck{}
