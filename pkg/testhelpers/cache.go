package testhelpers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func StartValkeyContainer(ctx context.Context, t *testing.T) (string, func()) {
	req := testcontainers.ContainerRequest{
		Image:        "valkey/valkey:8.1",
		ExposedPorts: []string{"6379"},
		Cmd:          []string{"valkey-server", "--appendonly", "yes", "--protected-mode", "no"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
	}
	valkeyContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatal(err)
	}

	host, err := valkeyContainer.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := valkeyContainer.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatal(err)
	}
	addr := host + ":" + port.Port()
	return addr, func() {
		_ = valkeyContainer.Terminate(ctx)
	}
}
