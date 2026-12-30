package checks

import (
	"context"
	"fmt"
	"time"

	"github.com/openbao/openbao/api/v2"
)

const (
	kvv2MountPath  = "kv"
	kvv2SecretPath = "a/key"
	kvv2Value      = "known-value"
)

func setupKVv2(ctx context.Context, client *api.Client, mountPath, secretPath, value string) error {
	err := client.Sys().Mount(mountPath, &api.MountInput{
		Type: "kv",
		Options: map[string]string{
			"version": "2",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to mount kv: %w", err)
	}

	for {
		_, err = client.KVv2(mountPath).Put(ctx, secretPath, map[string]any{
			"value": value,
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

func verifyKVv2(ctx context.Context, client *api.Client, mountPath, secretPath, want string) error {
	secret, err := client.KVv2(mountPath).Get(ctx, secretPath)
	for err != nil && ctx.Err() == nil {
		time.Sleep(500 * time.Millisecond)
		if ctx.Err() != nil {
			break
		}
		secret, err = client.KVv2(mountPath).Get(ctx, secretPath)
	}
	if err != nil {
		return fmt.Errorf("error while trying to read kv: %w", err)
	}
	if secret == nil || secret.Data == nil {
		return fmt.Errorf("kv secret is empty")
	}
	if valueGot := secret.Data["value"]; valueGot != want {
		return fmt.Errorf("read value from kv is not the same: got = %v, want = %v", valueGot, want)
	}
	return nil
}
