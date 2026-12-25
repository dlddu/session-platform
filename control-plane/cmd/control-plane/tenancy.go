package main

import (
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"

	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/tenancy"
)

// tenancyConfig is docs/prd/multitenancy.md's deployment input: the tenant
// set (AC-K3), the audience a tenant token must be minted for (AC-K1) and the
// ServiceAccounts whose chat writes are a person's own words (AC-N7).
type tenancyConfig struct {
	tenants            *tenancy.Config
	audience           string
	personChatAccounts []string
}

func loadTenancyConfig() (tenancyConfig, error) {
	tenants, err := tenancy.Parse(os.Getenv("SESSION_PLATFORM_TENANTS"))
	if err != nil {
		return tenancyConfig{}, fmt.Errorf("SESSION_PLATFORM_TENANTS: %w", err)
	}
	personChat, err := tenancy.ParseServiceAccounts(os.Getenv("PERSON_CHAT_SERVICE_ACCOUNTS"))
	if err != nil {
		return tenancyConfig{}, fmt.Errorf("PERSON_CHAT_SERVICE_ACCOUNTS: %w", err)
	}
	return tenancyConfig{tenants: tenants, audience: env("TENANT_TOKEN_AUDIENCE", tenancy.DefaultAudience),
		personChatAccounts: personChat}, nil
}

func (c tenancyConfig) apiOption(client kubernetes.Interface) api.Option {
	return api.WithTenancy(tenancy.NewTokenReviewResolver(client, c.audience, c.tenants), c.tenants)
}
